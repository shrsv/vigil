package main

import (
	"cmp"
	"errors"
	"log"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/shrsv/vigil/internal/cloud"
	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/platform"
	"github.com/shrsv/vigil/internal/store"
)

// Vigil is the service the UI calls. Its exported methods are bound to
// TypeScript.
type Vigil struct {
	app         *application.App
	store       *store.Store
	notifier    *notifications.NotificationService
	main, quick *application.WebviewWindow
	tray        *tray
	cloud       *cloud.Client
	syncSoon    chan struct{}
	updating    sync.Mutex // one update check at a time

	mu           sync.Mutex
	stopTap      func()
	pausedUntil  time.Time
	updateReady  string
	updatesOn    bool
	hotkeyFailed bool
}

type SlotView struct {
	Start     int64  `json:"start"`
	Label     string `json:"label"`
	End       string `json:"end"`
	Active    bool   `json:"active"` // inside the hours that prompt
	Text      string `json:"text"`
	Conscious string `json:"conscious"`
	Current   bool   `json:"current"` // the slot now running
	Ended     bool   `json:"ended"`
	Pending   bool   `json:"pending"`
}

type DayView struct {
	Date    string     `json:"date"` // 2006-01-02
	Title   string     `json:"title"`
	IsToday bool       `json:"isToday"`
	Slots   []SlotView `json:"slots"`
	Pending int        `json:"pending"`
	Yes     int        `json:"yes"`
	KindOf  int        `json:"kindOf"`
	No      int        `json:"no"`
	Target  int        `json:"target"`
}

type Status struct {
	Version      string `json:"version"`
	Platform     string `json:"platform"` // "windows" or "linux"
	UpdateReady  string `json:"updateReady"`
	HotkeyFailed bool   `json:"hotkeyFailed"`
}

// Day returns one local day; an empty date means today.
func (v *Vigil) Day(date string) (DayView, error) {
	now := time.Now()
	day := now
	if date != "" {
		var err error
		if day, err = time.ParseInLocation(time.DateOnly, date, time.Local); err != nil {
			return DayView{}, err
		}
	}
	set, err := v.store.Settings()
	if err != nil {
		return DayView{}, err
	}
	entries, err := v.store.Day(day)
	if err != nil {
		return DayView{}, err
	}
	view := DayView{
		Date:    day.Format(time.DateOnly),
		Title:   day.Format("Monday, 2 January 2006"),
		IsToday: day.Format(time.DateOnly) == now.Format(time.DateOnly),
		Target:  set.TargetSlots,
		Slots:   []SlotView{},
	}
	shown := map[int64]bool{}
	add := func(start, end time.Time, active bool, e domain.Entry) {
		s := SlotView{
			Start:     start.Unix(),
			Label:     start.Format("15:04"),
			End:       end.Format("15:04"),
			Active:    active,
			Text:      e.Text,
			Conscious: e.Conscious,
			Current:   !now.Before(start) && now.Before(end),
			Ended:     !end.After(now),
		}
		if s.Active && s.Ended && !e.Filled() {
			s.Pending = true
			view.Pending++
		}
		view.Slots = append(view.Slots, s)
	}
	// Every slot of the day can be filled in; the active hours only decide
	// which ones prompt and count as pending.
	active := map[int64]bool{}
	for _, slot := range domain.DaySlots(day, set) {
		active[slot.Start.Unix()] = true
	}
	for _, slot := range domain.AllSlots(day, set) {
		e, ok := domain.Covering(entries, slot.Start)
		if ok {
			shown[e.SlotStart] = true
		}
		add(slot.Start, slot.End, active[slot.Start.Unix()], e)
	}
	// Entries made with another slot length or alignment
	// still get a row, so nothing recorded is ever hidden.
	for _, e := range entries {
		if e.Filled() && !shown[e.SlotStart] {
			start := time.Unix(e.SlotStart, 0)
			add(start, start.Add(time.Duration(e.DurationMin)*time.Minute), false, e)
		}
	}
	slices.SortFunc(view.Slots, func(a, b SlotView) int { return cmp.Compare(a.Start, b.Start) })
	for _, s := range view.Slots {
		switch s.Conscious {
		case domain.Yes:
			view.Yes++
		case domain.KindOf:
			view.KindOf++
		case domain.No:
			view.No++
		}
	}
	return view, nil
}

// RecordedDays lists the dates of a month ("2006-01") that have entries.
func (v *Vigil) RecordedDays(month string) ([]string, error) {
	from, err := time.ParseInLocation("2006-01", month, time.Local)
	if err != nil {
		return nil, err
	}
	// Include the neighbouring weeks a calendar grid shows.
	return v.store.Days(from.AddDate(0, 0, -7), from.AddDate(0, 1, 14))
}

func (v *Vigil) SetText(start int64, text string) error {
	return v.patch(start, &text, nil)
}

func (v *Vigil) SetConscious(start int64, conscious string) error {
	return v.patch(start, nil, &conscious)
}

// Clear removes both the text and the answer of a slot.
func (v *Vigil) Clear(start int64) error {
	var none string
	return v.patch(start, &none, &none)
}

// Fill applies the non-empty values to several slots at once.
func (v *Vigil) Fill(starts []int64, text, conscious string) error {
	var t, c *string
	if text != "" {
		t = &text
	}
	if conscious != "" {
		c = &conscious
	}
	for _, start := range starts {
		if err := v.patch(start, t, c); err != nil {
			return err
		}
	}
	return nil
}

func (v *Vigil) patch(start int64, text, conscious *string) error {
	set, err := v.store.Settings()
	if err != nil {
		return err
	}
	// An existing longer entry may cover this slot; edit that one.
	entries, err := v.store.Day(time.Unix(start, 0))
	if err != nil {
		return err
	}
	duration := set.SlotMinutes
	if e, ok := domain.Covering(entries, time.Unix(start, 0)); ok {
		start, duration = e.SlotStart, e.DurationMin
	}
	if err := v.store.Patch(start, duration, text, conscious); err != nil {
		return err
	}
	v.changed()
	return nil
}

func (v *Vigil) Settings() (domain.Settings, error) { return v.store.Settings() }

func (v *Vigil) SaveSettings(set domain.Settings) error {
	if _, ok := platform.DoubleTapKeys[set.Hotkey]; !ok && set.Hotkey != "none" {
		return errors.New("unknown shortcut")
	}
	if err := v.store.SaveSettings(set); err != nil {
		return err
	}
	v.applySettings(set)
	v.changed()
	return nil
}

// applySettings puts saved or synced settings into effect.
func (v *Vigil) applySettings(set domain.Settings) {
	v.watchHotkey(set.Hotkey)
	v.registerActions(set)
	v.tray.stop()
	v.app.Event.Emit("theme")
}

func (v *Vigil) Status() Status {
	v.mu.Lock()
	defer v.mu.Unlock()
	return Status{Version: version, Platform: runtime.GOOS, UpdateReady: v.updateReady, HotkeyFailed: v.hotkeyFailed}
}

// appImage is the AppImage file this copy runs from, or "". Its executable
// lives in a temporary mount, so login must start the file itself.
func appImage() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	return os.Getenv("APPIMAGE")
}

// Autostart reports whether Vigil starts at login.
func (v *Vigil) Autostart() (bool, error) {
	if appImage() != "" {
		return platform.AutostartFileExists()
	}
	return v.app.Autostart.IsEnabled()
}

func (v *Vigil) SetAutostart(on bool) error {
	if image := appImage(); image != "" {
		return platform.SetAutostartFile(on, image)
	}
	if on {
		return v.app.Autostart.EnableWithOptions(application.AutostartOptions{Arguments: []string{"--hidden"}})
	}
	return v.app.Autostart.Disable()
}

// refreshAutostart follows an AppImage that has been moved or renamed.
func (v *Vigil) refreshAutostart() {
	image := appImage()
	if image == "" {
		return
	}
	if on, err := platform.AutostartFileExists(); err == nil && on {
		if err := platform.SetAutostartFile(true, image); err != nil {
			log.Printf("start at login: %v", err)
		}
	}
}

// HideWindow hides the quick entry window, or the main window.
func (v *Vigil) HideWindow(quick bool) {
	if quick {
		v.quick.Hide()
		return
	}
	v.main.Hide()
}

// TestTray previews the tray animation of unsaved settings.
func (v *Vigil) TestTray(set domain.Settings) error {
	if err := set.Validate(); err != nil {
		return err
	}
	if set.Tray.Seconds == 0 || set.Tray.Seconds > 10 {
		set.Tray.Seconds = 10
	}
	v.tray.alert(set.Tray)
	return nil
}

// TestNotification shows a sample notification with unsaved wording.
func (v *Vigil) TestNotification(set domain.Settings) error {
	if err := set.Validate(); err != nil {
		return err
	}
	v.registerActions(set)
	return v.sendPrompt(set, sampleSlot(set), testSlot)
}

// sampleSlot is the slot that has just ended, for previews.
func sampleSlot(set domain.Settings) domain.Slot {
	length := time.Duration(set.SlotMinutes) * time.Minute
	end := time.Now().Truncate(length)
	return domain.Slot{Start: end.Add(-length), End: end}
}

// Variables lists the placeholders notification wording can use.
func (v *Vigil) Variables() []domain.Variable { return domain.Variables }

type Preview struct {
	Title   string `json:"title"`
	Body    string `json:"body"`
	Summary string `json:"summary"`
}

// Preview renders unsaved wording with today's numbers.
func (v *Vigil) Preview(set domain.Settings) (Preview, error) {
	if set.SlotMinutes < 1 {
		return Preview{}, errors.New("slot length is not set")
	}
	values := v.values(set, sampleSlot(set))
	return Preview{
		Title:   domain.Render(set.NotifyTitle, values),
		Body:    domain.Render(set.NotifyBody, values),
		Summary: domain.Render(set.SummaryTitle, values),
	}, nil
}

func (v *Vigil) showQuick() { v.showQuickAt(0) }

// showQuickAt opens Quick Entry ready to write in the slot that starts at
// start, or on the current slot if start is 0.
func (v *Vigil) showQuickAt(start int64) {
	v.quick.Show()
	v.quick.Center()
	v.focus(v.quick)
	v.app.Event.Emit("open:quick", start)
}

func (v *Vigil) showMain() { v.openMain("day") }

// OpenMain leaves Quick Entry for the main window, on the "day" or "settings"
// tab.
func (v *Vigil) OpenMain(tab string) {
	v.quick.Hide()
	v.openMain(tab)
}

func (v *Vigil) openMain(tab string) {
	v.main.Show()
	v.main.Restore()
	v.focus(v.main)
	v.app.Event.Emit("open:main", tab)
}

func (v *Vigil) focus(w *application.WebviewWindow) {
	application.InvokeSync(func() {
		if !platform.ForceForeground(w.NativeWindow()) {
			log.Printf("window %q did not get keyboard focus", w.Name())
		}
	})
	w.Focus() // moves focus into the web view
	v.acknowledge()
}

// changed tells the windows and the tray that entries or settings moved.
func (v *Vigil) changed() {
	v.app.Event.Emit("changed")
	v.refreshTray()
}
