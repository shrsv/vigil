// Command vigil records what you did in every slot of the day.
package main

import (
	"embed"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"github.com/wailsapp/wails/v3/pkg/updater"

	"github.com/shrsv/vigil/internal/cloud"
	"github.com/shrsv/vigil/internal/platform"
	"github.com/shrsv/vigil/internal/store"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed VERSION
var versionFile string

//go:embed build/update_public_key.pub
var updatePublicKey []byte

var version = strings.TrimSpace(versionFile)

func main() {
	// A process started to apply an update does that and exits here.
	updater.HandleHelperMode()

	logFile := openLog()
	defer logFile.Close()

	if moved, err := platform.LeaveLegacyExeName(); err != nil {
		log.Printf("renaming the app: %v", err)
	} else if moved {
		return
	}

	db, err := openStore()
	if err != nil {
		log.Fatalf("opening database: %v", err)
	}
	defer db.Close()

	notifier := notifications.New()
	host, _ := os.Hostname()
	vigil := &Vigil{
		store: db, notifier: notifier, syncSoon: make(chan struct{}, 1),
		cloud: &cloud.Client{Store: db, Secrets: platform.Secrets{}, DefaultServer: defaultServer, Device: host},
	}
	hidden := vigil.relaunchedByUpdate() || slices.Contains(os.Args[1:], "--hidden")

	app := application.New(application.Options{
		Name:        "Vigil",
		Description: "Record what you did, every slot of the day",
		Logger:      slog.New(slog.NewTextHandler(log.Writer(), nil)),
		Services: []application.Service{
			application.NewService(notifier),
			application.NewService(vigil),
		},
		Assets:  application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Windows: application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		Linux:   application.LinuxOptions{DisableQuitOnLastWindowClosed: true},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.hexmos.vigil",
			// "vigil --quick" lets a desktop keyboard shortcut open Quick Entry.
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if slices.Contains(data.Args, "--quick") {
					vigil.showQuick()
					return
				}
				vigil.showMain()
			},
		},
	})
	vigil.app = app

	vigil.main = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "main", Title: "Vigil",
		Width: 960, Height: 760, MinWidth: 420, MinHeight: 480,
		Hidden: hidden,
		URL:    "/",
	})
	vigil.quick = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "quick", Title: "Vigil Quick Entry",
		Width: 820, Height: 560,
		Frameless: true, AlwaysOnTop: true, Hidden: true,
		URL: "/?view=quick",
	})
	// Closing a window keeps the app alive in the tray.
	for _, w := range []*application.WebviewWindow{vigil.main, vigil.quick} {
		w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			e.Cancel()
			w.Hide()
		})
		if runtime.GOOS == "linux" {
			passUndoKeys(w)
		}
	}

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		vigil.start(updatePublicKey)
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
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

func openStore() (*store.Store, error) {
	base, err := os.UserConfigDir() // %APPDATA% on Windows
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "Vigil")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return store.Open(filepath.Join(dir, "vigil.db"))
}

// openLog sends logging to <user cache dir>/Vigil/app.log: a GUI app has no
// console, so this is how field problems get diagnosed.
func openLog() io.Closer {
	nothing := io.NopCloser(nil)
	base, err := os.UserCacheDir()
	if err != nil {
		return nothing
	}
	dir := filepath.Join(base, "Vigil")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nothing
	}
	path := filepath.Join(dir, "app.log")
	if fi, err := os.Stat(path); err == nil && fi.Size() > 5<<20 {
		os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nothing
	}
	log.SetOutput(f)
	return f
}
