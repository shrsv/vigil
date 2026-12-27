//go:build !android

package platform

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

type fakeSaver struct{ active bool }

func (f *fakeSaver) GetActive() (bool, *dbus.Error) { return f.active, nil }

// privateBus starts a bus of its own, so the test never sees the real desktop.
func privateBus(t *testing.T) func() *dbus.Conn {
	t.Helper()
	cmd := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skipf("dbus-daemon: %v", err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	address, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return func() *dbus.Conn {
		conn, err := dbus.Connect(strings.TrimSpace(address))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
}

func TestScreenSaverActive(t *testing.T) {
	connect := privateBus(t)
	client := connect()
	if locked, known := screenSaverActive(client); locked || known {
		t.Fatalf("with no screen saver: locked %v, known %v", locked, known)
	}
	for _, s := range screenSavers {
		server, saver := connect(), &fakeSaver{active: true}
		if err := server.Export(saver, s.path, s.name); err != nil {
			t.Fatal(err)
		}
		if _, err := server.RequestName(s.name, dbus.NameFlagDoNotQueue); err != nil {
			t.Fatal(err)
		}
		if locked, known := screenSaverActive(client); !locked || !known {
			t.Errorf("%s active: locked %v, known %v", s.name, locked, known)
		}
		saver.active = false
		if locked, known := screenSaverActive(client); locked || !known {
			t.Errorf("%s idle: locked %v, known %v", s.name, locked, known)
		}
		server.Close()
	}
}
