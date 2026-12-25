package main

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"

	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/platform"
	"github.com/shrsv/vigil/internal/scheduler"
)

const (
	slotCategory = "slot"
	testSlot     = "test"
	releases     = "https://github.com/shrsv/vigil/releases"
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

	go v.schedule()
	go v.checkForUpdates(publicKey)
}

// registerActions defines the reply box and buttons of slot notifications.
func (v *Vigil) registerActions(set domain.Settings) {
	err := v.notifier.RegisterNotificationCategory(notifications.NotificationCategory{
		ID: slotCategory,
		Actions: []notifications.NotificationAction{
			{ID: domain.Yes, Title: "Yes"},
			{ID: domain.KindOf, Title: "Kind of"},
			{ID: domain.No, Title: "No"},
		},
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
		entries, err := v.store.Day(now)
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
		err = v.sendPrompt(set, a.Slot, a.Pending, strconv.FormatInt(a.Slot.Start.Unix(), 10))
	case scheduler.Summary:
		err = v.notifier.SendNotification(notifications.NotificationOptions{
			ID:    "summary",
			Title: domain.Render(set.SummaryTitle, a.Slot, a.Pending),
			Body:  "Click to fill them in.",
			Sound: sound(set),
		})
	}
	if err != nil {
		log.Printf("notification: %v", err)
	}
}

// sendPrompt asks about one slot. id is the slot's start time, or testSlot.
func (v *Vigil) sendPrompt(set domain.Settings, slot domain.Slot, pending int, id string) error {
	return v.notifier.SendNotificationWithActions(notifications.NotificationOptions{
		ID:         "slot-" + id,
		Title:      domain.Render(set.NotifyTitle, slot, pending),
		Body:       domain.Render(set.NotifyBody, slot, pending),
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
	if err != nil || r.ActionIdentifier == notifications.DefaultActionIdentifier {
		v.showQuick()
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
		v.showQuick()
		return
	}
	if err := v.patch(start, text, conscious); err != nil {
		log.Printf("saving from notification: %v", err)
	}
}

// checkForUpdates downloads new releases quietly; the user picks when to
// restart. Pre-release builds follow the beta manifest.
func (v *Vigil) checkForUpdates(publicKey []byte) {
	url := releases + "/latest/download/manifest.json"
	if strings.Contains(version, "-") {
		url = releases + "/download/beta/manifest.json"
	}
	provider, err := endpoint.New(endpoint.Config{URL: url})
	if err != nil {
		log.Printf("updater: %v", err)
		return
	}
	err = v.app.Updater.Init(updater.Config{
		CurrentVersion: version,
		Providers:      []updater.Provider{provider},
		PublicKey:      publicKey,
	})
	if err != nil {
		log.Printf("updater: %v", err)
		return
	}
	for ; ; time.Sleep(4 * time.Hour) {
		ctx := context.Background()
		release, err := v.app.Updater.Check(ctx)
		if err != nil || release == nil {
			if err != nil {
				log.Printf("update check: %v", err)
			}
			continue
		}
		if err := v.app.Updater.DownloadAndInstall(ctx); err != nil {
			log.Printf("update download: %v", err)
			continue
		}
		v.mu.Lock()
		v.updateReady = release.Version
		v.mu.Unlock()
		v.app.Event.Emit("changed")
		return
	}
}

// RestartToUpdate applies a downloaded update.
func (v *Vigil) RestartToUpdate() error {
	return v.app.Updater.Restart(context.Background())
}
