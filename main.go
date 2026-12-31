// Command vigil records what you did in every slot of the day.
package main

import (
	"embed"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/updater"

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
	// A phone calls main again for a new screen; see app_android.go.
	if alreadyRunning() {
		return
	}

	// A process started to apply an update does that and exits here.
	updater.HandleHelperMode()

	logFile := openLog()
	defer logFile.Close()

	if moved, err := platform.LeaveLegacyExeName(); err != nil {
		log.Printf("renaming the app: %v", err)
	} else if moved {
		return
	}

	db, client, err := openCore()
	if err != nil {
		log.Fatalf("opening database: %v", err)
	}
	defer db.Close()

	vigil := &Vigil{store: db, cloud: client, syncSoon: make(chan struct{}, 1)}
	options := application.Options{
		Name:        "Vigil",
		Description: "Record what you did, every slot of the day",
		Logger:      slog.New(slog.NewTextHandler(log.Writer(), nil)),
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	}
	hidden := vigil.platformOptions(&options)
	options.Services = append(options.Services, application.NewService(vigil))
	app := application.New(options)
	vigil.app = app
	client.OnChange(func() { app.Event.Emit("sync") })
	vigil.newWindows(hidden)

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		vigil.start(updatePublicKey)
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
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
	// Without a console, a runtime crash would otherwise leave no trace.
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		log.Printf("crash log: %v", err)
	}
	return f
}
