package main

import (
	"log"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/shrsv/vigil/internal/dismiss"
	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/platform"
	"github.com/shrsv/vigil/internal/scheduler"
)

const (
	slotCategory = "slot"
	testSlot     = "test"
	writeAction  = "write"
)

func (v *Vigil) start(publicKey []byte) {
	v.tray = newTray(v)

	v.notifier.OnNotificationResponse(v.onToast)

	set, err := v.store.Settings()
	if err != nil {
		log.Printf("loading settings: %v", err)
		set = domain.DefaultSettings()
	}
	v.registerActions(set)
	v.watchHotkey(set.Hotkey)
	if err := v.app.GlobalShortcut.Register("Ctrl+Alt+Space", v.showQuick); err != nil {
		log.Printf("backup shortcut unavailable: %v", err)
	}

	v.refreshAutostart()
	go platform.FollowDarkTheme(application.InvokeSync)
	go v.schedule()
	go v.autoUpdate(publicKey)
	go v.syncLoop()
	go v.dismissQuick()
}

// dismissQuick puts Quick Entry away in the tray once something else is
// clicked. It looks at the window instead of trusting focus events, which also
// arrive while the window is still opening.
func (v *Vigil) dismissQuick() {
	var watch dismiss.Watcher
	for range time.Tick(150 * time.Millisecond) {
		visible := v.quick.IsVisible()
		if watch.Left(visible, visible && v.quick.IsFocused()) {
			v.quick.Hide()
		}
	}
}

// registerActions defines the reply box and buttons of slot notifications.
func (v *Vigil) registerActions(set domain.Settings) {
	actions := []notifications.NotificationAction{
		{ID: domain.Yes, Title: "Yes"},
		{ID: domain.KindOf, Title: "Kind of"},
		{ID: domain.No, Title: "No"},
	}
	if runtime.GOOS == "linux" {
		// Linux notifications have no reply box, so this opens Quick Entry.
		actions = append(actions, notifications.NotificationAction{ID: writeAction, Title: "Write…"})
	}
	err := v.notifier.RegisterNotificationCategory(notifications.NotificationCategory{
		ID:               slotCategory,
		Actions:          actions,
		HasReplyField:    true,
		ReplyPlaceholder: set.ReplyPlaceholder,
		ReplyButtonTitle: "Log",
	})
	if err != nil {
		log.Printf("registering notification actions: %v", err)
	}
}

// watchHotkey replaces the double-tap shortcut.
func (v *Vigil) watchHotkey(key string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.stopTap != nil {
		v.stopTap()
		v.stopTap = nil
	}
	v.hotkeyFailed = false
	if key == "none" {
		return
	}
	stop, err := platform.WatchDoubleTap(key, v.showQuick)
	if err != nil {
		log.Printf("double-tap shortcut: %v", err)
		v.hotkeyFailed = true
		return
	}
	v.stopTap = stop
}

func (v *Vigil) schedule() {
	var sched scheduler.Scheduler
	wasPending := -1
	for ; ; time.Sleep(5 * time.Second) {
		// Round(0) drops the monotonic reading so sleep is noticed.
		now := time.Now().Round(0)
		set, err := v.store.Settings()
		if err != nil {
			log.Printf("scheduler: %v", err)
			continue
		}
		entries, err := v.store.Recent(now)
		if err != nil {
			log.Printf("scheduler: %v", err)
			continue
		}
		v.mu.Lock()
		muted := !set.Notifications || now.Before(v.pausedUntil)
		v.mu.Unlock()

		action := sched.Step(now, set, entries, platform.ScreenLocked(), muted)
		if pending := len(domain.Pending(now, set, entries)); pending != wasPending {
			wasPending = pending
			v.changed()
		}
		if action.Kind != scheduler.None {
			v.notify(action, set)
			v.tray.alert(set.Tray)
		}
	}
}

func (v *Vigil) notify(a scheduler.Action, set domain.Settings) {
	var err error
	switch a.Kind {
	case scheduler.Prompt:
		err = v.sendPrompt(set, a.Slot, strconv.FormatInt(a.Slot.Start.Unix(), 10))
	case scheduler.Summary:
		var data map[string]any
		if a.Slot.Start.Day() != time.Now().Day() {
			data = map[string]any{"slot": strconv.FormatInt(a.Slot.Start.Unix(), 10)}
		}
		err = v.notifier.SendNotification(notifications.NotificationOptions{
			ID:    "summary",
			Data:  data,
			Title: domain.Render(set.SummaryTitle, v.values(set, a.Slot)),
			Body:  "Click to fill them in.",
			Sound: sound(set),
		})
	}
	if err != nil {
		log.Printf("notification: %v", err)
	}
}

// values fills the notification variables from today's entries.
func (v *Vigil) values(set domain.Settings, slot domain.Slot) map[string]string {
	now := time.Now()
	entries, err := v.store.Recent(now)
	if err != nil {
		log.Printf("notification wording: %v", err)
	}
	return domain.Values(now, set, entries, slot)
}

// sendPrompt asks about one slot. id is the slot's start time, or testSlot.
func (v *Vigil) sendPrompt(set domain.Settings, slot domain.Slot, id string) error {
	values := v.values(set, slot)
	return v.notifier.SendNotificationWithActions(notifications.NotificationOptions{
		ID:         "slot-" + id,
		Title:      domain.Render(set.NotifyTitle, values),
		Body:       domain.Render(set.NotifyBody, values),
		CategoryID: slotCategory,
		Data:       map[string]any{"slot": id},
		Sound:      sound(set),
	})
}

func sound(set domain.Settings) *notifications.NotificationSound {
	if set.Sound {
		return nil
	}
	return &notifications.NotificationSound{Silent: true}
}

// onToast handles a notification click, button or reply.
func (v *Vigil) onToast(result notifications.NotificationResult) {
	if result.Error != nil {
		log.Printf("notification response: %v", result.Error)
		return
	}
	r := result.Response
	raw, _ := r.UserInfo["slot"].(string)
	if raw == testSlot {
		return // a preview from Settings records nothing
	}
	start, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		v.showQuick() // the summary, which is about no slot in particular
		return
	}
	if r.ActionIdentifier == writeAction || r.ActionIdentifier == notifications.DefaultActionIdentifier {
		v.showQuickAt(start)
		return
	}
	var text, conscious *string
	if t := strings.TrimSpace(r.UserText); t != "" {
		text = &t
	}
	if a := r.ActionIdentifier; a != "" && domain.ValidConscious(a) {
		conscious = &a
	}
	if text == nil && conscious == nil {
		v.showQuickAt(start)
		return
	}
	if err := v.patch(start, text, conscious); err != nil {
		log.Printf("saving from notification: %v", err)
	}
}
