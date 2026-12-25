package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutostartFile(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("AppData", config) // os.UserConfigDir on Windows
	if err := SetAutostartFile(false, ""); err != nil {
		t.Fatal(err)
	}
	if err := SetAutostartFile(true, "/home/a b/Vigil.AppImage"); err != nil {
		t.Fatal(err)
	}
	on, err := AutostartFileExists()
	raw, _ := os.ReadFile(filepath.Join(config, "autostart", "vigil.desktop"))
	if err != nil || !on || !strings.Contains(string(raw), `Exec="/home/a b/Vigil.AppImage" --hidden`) {
		t.Fatalf("on=%v err=%v\n%s", on, err, raw)
	}
	if err := SetAutostartFile(false, ""); err != nil {
		t.Fatal(err)
	}
	if on, _ := AutostartFileExists(); on {
		t.Fatal("still enabled")
	}
}
