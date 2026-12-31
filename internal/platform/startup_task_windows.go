//go:build windows

package platform

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows/registry"
)

// taskName is per account, because task names are shared by the whole PC. The
// uninstaller (project.nsi) builds the same name.
func taskName() string { return "Vigil (" + os.Getenv("USERNAME") + ")" }

func schtasks(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "schtasks.exe", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // no console window
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("schtasks: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// StartupTask reports whether the logon task exists, and whether it is enabled.
func StartupTask() (exists, enabled bool) {
	doc, err := schtasks("/Query", "/TN", taskName(), "/XML")
	if err != nil {
		return false, false
	}
	return true, !taskDisabled(doc)
}

// SetStartupTask makes program start at login, replacing any earlier task.
func SetStartupTask(program string) error {
	me, err := user.Current()
	if err != nil {
		return err
	}
	f, err := os.CreateTemp("", "vigil-task-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(startupTaskXML(me.Username, program))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	_, err = schtasks("/Create", "/TN", taskName(), "/XML", f.Name(), "/F")
	return err
}

// RemoveStartupTask removes the logon task, if there is one.
func RemoveStartupTask() error {
	if exists, _ := StartupTask(); !exists {
		return nil
	}
	_, err := schtasks("/Delete", "/TN", taskName(), "/F")
	return err
}

// RunEntryDisabled reports whether the user switched the Run key entry name off
// in Windows' own startup list.
func RunEntryDisabled(name string) bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	state, _, err := key.GetBinaryValue(name)
	return err == nil && len(state) > 0 && state[0]&1 == 1
}
