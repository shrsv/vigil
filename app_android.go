package main

import (
	"context"
	"encoding/json"
	"log"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/mobile"
)

// The phone app has one window, and no tray, shortcut or notification service:
// the Java host posts notifications and keeps the alarm (see bridge_android.go).

type notifierService = struct{}

// now is the wall clock: without the monotonic reading, time asleep counts.
func now() time.Time { return time.Now().Round(0) }

// SetBars colors the system bars to match the theme on screen.
func (v *Vigil) SetBars(dark bool) {
	theme := "light"
	if dark {
		theme = "dark"
	}
	hostCall("bars", theme)
}

// ShowKeyboard is needed because a page cannot open the keyboard by itself.
func (v *Vigil) ShowKeyboard() { hostCall("keyboard", "") }

var mainStarted atomic.Bool

// alreadyRunning is for a screen opened in a process that outlived the last one,
// as after Back. Wails calls main again for it, and a second application cannot
// run: the new screen joins the one that is running.
func alreadyRunning() bool { return mainStarted.Swap(true) }

// signInLink is where the server returns after sign-in; see the manifest.
const signInLink = "vigil://auth"

var (
	running     atomic.Pointer[Vigil] // the app, once its UI has started
	pendingOpen atomic.Int64          // 1 + the slot to open on, or 0
)

func (v *Vigil) platformOptions(*application.Options) (hidden bool) { return false }

func (v *Vigil) newWindows(bool) {
	v.main = v.app.Window.NewWithOptions(application.WebviewWindowOptions{Name: "main", Title: "Vigil", URL: "/"})
}

func (v *Vigil) start([]byte) {
	running.Store(v)
	go v.syncLoop()
	v.platformChanged()
	hostCall("askPermission", "")
}

// platformChanged re-arms the alarm and withdraws answered notifications.
func (v *Vigil) platformChanged() {
	plan, err := mobile.Core{Store: v.store}.Handle(context.Background(), now(), mobile.Refresh, "")
	if err != nil {
		log.Printf("alarm: %v", err)
		return
	}
	applyPlan(plan)
}

func applyPlan(plan mobile.Plan) {
	raw, err := json.Marshal(plan)
	if err != nil {
		log.Printf("alarm: %v", err)
		return
	}
	hostCall("apply", string(raw))
}

// registerActions is where the desktop redefines notification buttons.
func (v *Vigil) registerActions(domain.Settings) { v.platformChanged() }

// sendPrompt is only used by the test button here; alarms post their own.
func (v *Vigil) sendPrompt(set domain.Settings, slot domain.Slot, _ string) error {
	applyPlan(mobile.Plan{
		NextAlarm: -1, // leave the alarm as it is
		Post:      []mobile.Note{mobile.Prompt(set, v.values(set, slot), mobile.TestSlot)},
	})
	return nil
}

func (v *Vigil) watchHotkey(string) {}

func (v *Vigil) showQuick() { v.showQuickAt(0) }

// showQuickAt shows Quick Entry over the main window, on the slot that starts
// at start, or on the current slot if start is 0.
func (v *Vigil) showQuickAt(start int64) {
	pendingOpen.Store(start + 1) // for a page that is not listening yet
	v.app.Event.Emit("open:quick", start)
}

// PendingOpen is the slot Quick Entry was asked to open on, once, or -1.
func (v *Vigil) PendingOpen() int64 { return pendingOpen.Swap(0) - 1 }

func (v *Vigil) showMain() { v.openMain("day") }

func (v *Vigil) OpenMain(tab string) {
	v.app.Event.Emit("close:quick")
	v.openMain(tab)
}

func (v *Vigil) openMain(tab string) { v.app.Event.Emit("open:main", tab) }

func (v *Vigil) HideWindow(quick bool) {
	if quick {
		v.app.Event.Emit("close:quick")
	}
}

func (v *Vigil) signIn(ctx context.Context, server string) error {
	return v.cloud.SignInByLink(ctx, server, signInLink, func(address string) error {
		hostCall("openURL", address)
		return nil
	})
}

// Phone reports what could keep prompts from arriving.
func (v *Vigil) Phone() (Phone, error) {
	var p Phone
	if err := json.Unmarshal([]byte(hostCall("health", "")), &p); err != nil {
		return p, err
	}
	var err error
	p.Alarms, err = mobile.Core{Store: v.store}.Log()
	return p, err
}

// OpenPhoneSetting opens the system page for "notifications", "alarms",
// "battery" or "autostart".
func (v *Vigil) OpenPhoneSetting(name string) { hostCall("openSetting", name) }
