//go:build !android

package main

import (
	"context"
	"log"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"github.com/wailsapp/wails/v3/pkg/updater"

	"github.com/shrsv/vigil/internal/platform"
)

type notifierService = *notifications.NotificationService

// platformOptions adds what the desktop app needs, and reports whether to start
// hidden in the tray.
func (v *Vigil) platformOptions(o *application.Options) (hidden bool) {
	v.notifier = notifications.New()
	o.Services = []application.Service{application.NewService(v.notifier)}
	o.Windows = application.WindowsOptions{DisableQuitOnLastWindowClosed: true}
	o.Linux = application.LinuxOptions{DisableQuitOnLastWindowClosed: true}
	o.SingleInstance = &application.SingleInstanceOptions{
		UniqueID: "com.hexmos.vigil",
		// "vigil --quick" lets a desktop keyboard shortcut open Quick Entry.
		OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
			if slices.Contains(data.Args, "--quick") {
				v.showQuick()
				return
			}
			v.showMain()
		},
	}
	return v.relaunchedByUpdate() || slices.Contains(os.Args[1:], "--hidden")
}

func (v *Vigil) newWindows(hidden bool) {
	v.main = v.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "main", Title: "Vigil",
		Width: 960, Height: 760, MinWidth: 420, MinHeight: 480,
		Hidden: hidden,
		URL:    "/",
	})
	v.quick = v.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "quick", Title: "Vigil Quick Entry",
		Width: 820, Height: 560,
		Frameless: true, AlwaysOnTop: true, Hidden: true,
		URL: "/?view=quick",
	})
	v.mainReady, v.quickReady = readySignal(v.main), readySignal(v.quick)
	// Closing a window keeps the app alive in the tray.
	for _, w := range []*application.WebviewWindow{v.main, v.quick} {
		w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			e.Cancel()
			w.Hide()
		})
		if runtime.GOOS == "linux" {
			passUndoKeys(w)
		}
	}
}

// passUndoKeys gives the page the undo keys, which Wails keeps for itself on
// Linux. When the page does not use one, the text box being typed in gets it.
func passUndoKeys(w *application.WebviewWindow) {
	for key, press := range map[string]struct{ shift, command string }{
		"Ctrl+Z":       {"false", "undo"},
		"Ctrl+Shift+Z": {"true", "redo"},
	} {
		js := `if ((document.activeElement ?? document.body).dispatchEvent(new KeyboardEvent("keydown",
			{key: "z", code: "KeyZ", ctrlKey: true, shiftKey: ` + press.shift + `, bubbles: true, cancelable: true})))
			document.execCommand("` + press.command + `")`
		w.RegisterKeyBinding(key, func(application.Window) { w.ExecJS(js) })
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

func (v *Vigil) showQuick() { v.showQuickAt(0) }

// whenReady runs show once w's page has loaded. A shortcut, notification or
// second launch can ask for a window while the app is still starting, and
// focusing it before its web view exists crashes.
func whenReady(w *application.WebviewWindow, ready <-chan struct{}, show func()) {
	select {
	case <-ready:
		show()
	default:
		log.Printf("window %q is still loading; showing it when ready", w.Name())
		go func() {
			<-ready
			show()
		}()
	}
}

// readySignal is closed when w's page first loads.
func readySignal(w *application.WebviewWindow) <-chan struct{} {
	ready := make(chan struct{})
	var once sync.Once
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		once.Do(func() { close(ready) })
	})
	return ready
}

// showQuickAt opens Quick Entry ready to write in the slot that starts at
// start, or on the current slot if start is 0.
func (v *Vigil) showQuickAt(start int64) {
	whenReady(v.quick, v.quickReady, func() { v.presentQuick(start) })
}

func (v *Vigil) presentQuick(start int64) {
	v.requestSync()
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
	whenReady(v.main, v.mainReady, func() { v.presentMain(tab) })
}

func (v *Vigil) presentMain(tab string) {
	v.requestSync()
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

// SetBars is only used by the phone, whose system bars surround the app.
func (v *Vigil) SetBars(bool) {}

// ShowKeyboard is only used by the phone.
func (v *Vigil) ShowKeyboard() {}

// alreadyRunning is only true on a phone, where main can be called twice.
func alreadyRunning() bool { return false }

// PendingOpen is only used by the phone, which can be started by a notification.
func (v *Vigil) PendingOpen() int64 { return -1 }

// platformChanged has nothing to do: the tray follows changed().
func (v *Vigil) platformChanged() {}

func (v *Vigil) signIn(ctx context.Context, server string) error {
	return v.cloud.SignIn(ctx, server, v.app.Browser.OpenURL)
}

// Phone and OpenPhoneSetting are only used by the phone app.
func (v *Vigil) Phone() (Phone, error) { return Phone{}, nil }

func (v *Vigil) OpenPhoneSetting(string) {}

// updateManifest lists the desktop downloads of a release.
const updateManifest = "manifest.json"

// RestartToUpdate applies a downloaded update.
func (v *Vigil) RestartToUpdate() error {
	return v.app.Updater.Restart(context.Background())
}

// installUnattended applies a waiting update while no window is open.
func (v *Vigil) installUnattended() {
	set, err := v.store.Settings()
	if err != nil || !set.AutoUpdate || v.main.IsVisible() || v.quick.IsVisible() {
		return
	}
	if err := v.store.Put(relaunchKey, true); err != nil {
		log.Printf("update: %v", err)
		return
	}
	if err := v.RestartToUpdate(); err != nil {
		log.Printf("update restart: %v", err)
		_ = v.store.Put(relaunchKey, false)
		time.Sleep(time.Hour)
	}
}

// download fetches a release and stages it for the restart.
func (v *Vigil) download(ctx context.Context, _ *updater.Release) error {
	return v.app.Updater.DownloadAndInstall(ctx)
}
