package main

import (
	"bytes"
	"log"
	"math"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/icon"
)

// tray owns the tray icon. Only run() touches the icon; other code records
// what it wants and wakes it, so no caller ever waits on the UI thread.
type tray struct {
	v    *Vigil
	item *application.SystemTray
	wake chan struct{}

	mu      sync.Mutex
	set     domain.TraySettings
	pending int
	alerts  int // counts alert() calls, so a new one restarts the animation
	active  bool
}

func newTray(v *Vigil) *tray {
	item := v.app.SystemTray.New()
	if runtime.GOOS == "linux" {
		item.SetLabel("Vigil") // the tooltip's title, which is otherwise "Wails"
	}
	menu := v.app.NewMenu()
	menu.Add("Quick Entry").OnClick(func(*application.Context) { v.showQuick() })
	menu.Add("Open Vigil").OnClick(func(*application.Context) { v.showMain() })
	menu.Add("Pause for 1 hour").OnClick(func(*application.Context) {
		v.mu.Lock()
		v.pausedUntil = time.Now().Add(time.Hour)
		v.mu.Unlock()
	})
	menu.Add("Check for updates").OnClick(func(*application.Context) {
		go func() {
			v.showMain() // the update banner, or the settings, say what happened
			if _, err := v.CheckForUpdate(); err != nil {
				log.Printf("update: %v", err)
			}
		}()
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { v.app.Quit() })
	item.SetMenu(menu)
	item.OnClick(v.showQuick)
	item.OnDoubleClick(v.showMain)
	t := &tray{v: v, item: item, wake: make(chan struct{}, 1), set: domain.DefaultSettings().Tray}
	go t.run()
	t.poke()
	return t
}

// settle records the resting state: idle, or the pending colour and count.
func (t *tray) settle(set domain.TraySettings, pending int) {
	if t == nil {
		return // not created yet
	}
	t.mu.Lock()
	t.pending = pending
	if !t.active { // a running preview keeps its own settings
		t.set = set
	}
	t.mu.Unlock()
	t.poke()
}

// alert animates the icon as configured, replacing any running animation.
func (t *tray) alert(set domain.TraySettings) {
	if t == nil {
		return // not created yet
	}
	t.mu.Lock()
	t.set, t.active = set, true
	t.alerts++
	t.mu.Unlock()
	t.poke()
}

// stop ends any animation.
func (t *tray) stop() {
	if t == nil {
		return // not created yet
	}
	t.mu.Lock()
	t.active = false
	t.mu.Unlock()
	t.poke()
}

func (t *tray) poke() {
	select {
	case t.wake <- struct{}{}:
	default:
	}
}

const pulseFrames = 8

func (t *tray) run() {
	var (
		seen, frame int
		started     time.Time
		last        []byte
		tooltip     string
	)
	show := func(img []byte) {
		if !bytes.Equal(img, last) {
			t.item.SetIcon(img)
			last = img
		}
	}
	for {
		t.mu.Lock()
		set, pending := t.set, t.pending
		if t.alerts != seen {
			seen, frame, started = t.alerts, 0, time.Now()
		}
		if t.active && set.Seconds > 0 && time.Since(started) >= time.Duration(set.Seconds)*time.Second {
			t.active = false
		}
		active := t.active
		t.mu.Unlock()

		tip := "Vigil: all caught up"
		if pending > 0 {
			tip = "Vigil: " + strconv.Itoa(pending) + " pending"
		}
		if tip != tooltip {
			t.item.SetTooltip(tip)
			tooltip = tip
		}

		var next <-chan time.Time
		if active {
			show(animationFrame(set, frame))
			frame++
			interval := time.Duration(set.SpeedMs) * time.Millisecond
			if set.Animation == domain.Pulse {
				interval = max(interval/4, 60*time.Millisecond)
			}
			next = time.After(interval)
		} else {
			show(restingIcon(set, pending))
		}
		select {
		case <-t.wake:
		case <-next:
		}
	}
}

func restingIcon(set domain.TraySettings, pending int) []byte {
	if pending == 0 {
		return icon.PNG(icon.Parse(set.IdleColor), 0)
	}
	count := 0
	if set.ShowCount {
		count = pending
	}
	return icon.PNG(icon.Parse(set.PendingColor), count)
}

func animationFrame(set domain.TraySettings, i int) []byte {
	idle, alert := icon.Parse(set.IdleColor), icon.Parse(set.AlertColor)
	switch set.Animation {
	case domain.Blink:
		if i%2 == 1 {
			return icon.PNG(idle, 0)
		}
	case domain.Pulse:
		level := (1 + math.Cos(2*math.Pi*float64(i)/pulseFrames)) / 2
		return icon.PNG(icon.Mix(idle, alert, level), 0)
	}
	return icon.PNG(alert, 0)
}

func (v *Vigil) refreshTray() {
	if v.tray == nil {
		return
	}
	set, err := v.store.Settings()
	if err != nil {
		return
	}
	now := time.Now()
	entries, err := v.store.Recent(now)
	if err != nil {
		return
	}
	v.tray.settle(set.Tray, len(domain.Pending(now, set, entries)))
}

// acknowledge stops the animation once the user has opened Vigil.
func (v *Vigil) acknowledge() {
	v.tray.stop()
	v.refreshTray()
}
