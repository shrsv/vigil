//go:build windows

package platform

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"golang.org/x/sys/windows/registry"
)

// LeaveLegacyExeName renames an installed vigil.exe to WindowsExe, moves
// shortcuts and "start at login" to it and starts it. Updates replace the exe
// under its existing name, so existing installs have to do this themselves.
// When it reports true, the caller must exit.
func LeaveLegacyExeName() (bool, error) {
	old, err := os.Executable()
	if err != nil || !hasLegacyName(old) {
		return false, err
	}
	renamed := filepath.Join(filepath.Dir(old), WindowsExe)
	_ = os.Remove(renamed)
	// Windows allows a running exe to be renamed, just not overwritten.
	if err := os.Rename(old, renamed); err != nil {
		return false, err
	}
	cmd := exec.Command(renamed, os.Args[1:]...)
	if err := cmd.Start(); err != nil {
		return false, errors.Join(err, os.Rename(renamed, old))
	}
	// The new copy is running; a failure below only leaves a stale pointer.
	if err := moveAutostart(old, renamed); err != nil {
		log.Printf("moving start at login: %v", err)
	}
	if err := moveShortcuts(old, renamed); err != nil {
		log.Printf("moving shortcuts: %v", err)
	}
	return true, nil
}

func moveAutostart(old, renamed string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	command, _, err := key.GetStringValue("vigil")
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(old))
	return key.SetStringValue("vigil", pattern.ReplaceAllLiteralString(command, renamed))
}

const retarget = `
$shell = New-Object -ComObject WScript.Shell
$dirs = [Environment]::GetFolderPath('Programs'), [Environment]::GetFolderPath('Desktop'),
    "$env:APPDATA\Microsoft\Internet Explorer\Quick Launch\User Pinned\TaskBar"
Get-ChildItem -Path $dirs -Filter *.lnk -ErrorAction SilentlyContinue | ForEach-Object {
    $link = $shell.CreateShortcut($_.FullName)
    if ($link.TargetPath -eq $env:VIGIL_OLD) {
        $link.TargetPath = $env:VIGIL_NEW
        $link.Save()
    }
}`

func moveShortcuts(old, renamed string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", retarget)
	cmd.Env = append(os.Environ(), "VIGIL_OLD="+old, "VIGIL_NEW="+renamed)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // no console window
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, out)
	}
	return nil
}
