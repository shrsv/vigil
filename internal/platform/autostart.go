package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The XDG autostart entry, for Linux builds that must name the program to run
// themselves.

func autostartFile() (string, error) {
	dir, err := os.UserConfigDir() // $XDG_CONFIG_HOME or ~/.config
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", "vigil.desktop"), nil
}

// AutostartFileExists reports whether the entry is there.
func AutostartFileExists() (bool, error) {
	path, err := autostartFile()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// SetAutostartFile adds or removes the entry that starts program, in the tray,
// at login.
func SetAutostartFile(on bool, program string) error {
	path, err := autostartFile()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(path); !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if strings.ContainsAny(program, "\r\n") {
		return errors.New("the program path contains a line break")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Quoting per the Desktop Entry spec; % starts a field code.
	quoted := `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(program) + `"`
	return os.WriteFile(path, []byte("[Desktop Entry]\nType=Application\nName=Vigil\nExec="+quoted+
		" --hidden\nX-GNOME-Autostart-enabled=true\nTerminal=false\n"), 0o644)
}
