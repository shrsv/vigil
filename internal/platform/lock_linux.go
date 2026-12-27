//go:build !android

package platform

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// screenSavers answer GetActive, which is true while the screen is locked.
var screenSavers = []struct {
	name string
	path dbus.ObjectPath
}{
	{"org.cinnamon.ScreenSaver", "/org/cinnamon/ScreenSaver"},
	{"org.gnome.ScreenSaver", "/org/gnome/ScreenSaver"},
	{"org.mate.ScreenSaver", "/org/mate/ScreenSaver"},
	{"org.freedesktop.ScreenSaver", "/org/freedesktop/ScreenSaver"},
}

// lockTimeout bounds one question, since the scheduler waits for the answer.
const lockTimeout = 500 * time.Millisecond

// ScreenLocked reports whether the desktop's lock screen is showing. When no
// service can tell, it reports false, so notifications keep coming.
func ScreenLocked() bool {
	if conn, err := dbus.SessionBus(); err == nil {
		if locked, known := screenSaverActive(conn); known {
			return locked
		}
	}
	return sessionLocked()
}

// screenSaverActive asks the first screen saver that is running. It never
// starts one.
func screenSaverActive(conn *dbus.Conn) (locked, known bool) {
	for _, s := range screenSavers {
		ctx, cancel := context.WithTimeout(context.Background(), lockTimeout)
		err := conn.Object(s.name, s.path).
			CallWithContext(ctx, s.name+".GetActive", dbus.FlagNoAutoStart).Store(&locked)
		cancel()
		if err == nil {
			return locked, true
		}
	}
	return false, false
}

// sessionPath is this login's object, looked up once.
var sessionPath = sync.OnceValue(func() dbus.ObjectPath {
	var path dbus.ObjectPath
	conn, err := dbus.SystemBus()
	if err != nil {
		return ""
	}
	manager := conn.Object("org.freedesktop.login1", "/org/freedesktop/login1")
	ctx, cancel := context.WithTimeout(context.Background(), lockTimeout)
	defer cancel()
	if id := os.Getenv("XDG_SESSION_ID"); id != "" {
		_ = manager.CallWithContext(ctx, "org.freedesktop.login1.Manager.GetSession", 0, id).Store(&path)
	}
	return path
})

// sessionLocked asks logind, which knows of locks that report to it.
func sessionLocked() bool {
	path := sessionPath()
	if path == "" {
		return false
	}
	conn, err := dbus.SystemBus()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), lockTimeout)
	defer cancel()
	var locked bool
	err = conn.Object("org.freedesktop.login1", path).CallWithContext(ctx,
		"org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.login1.Session", "LockedHint").Store(&locked)
	return err == nil && locked
}
