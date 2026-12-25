//go:build windows

package platform

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	attachThreadInput   = user32.NewProc("AttachThreadInput")
	bringWindowToTop    = user32.NewProc("BringWindowToTop")
)

// ForceForeground gives a window keyboard focus. Windows refuses a plain
// SetForegroundWindow from a background app, so input is briefly shared with
// the current foreground thread. It reports whether the window got there.
func ForceForeground(hwnd unsafe.Pointer) bool {
	if hwnd == nil {
		return false
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	fg, _, _ := getForegroundWindow.Call()
	if fg != 0 && fg != uintptr(hwnd) {
		other, _ := windows.GetWindowThreadProcessId(windows.HWND(fg), nil)
		self := windows.GetCurrentThreadId()
		if other != 0 && other != self {
			attachThreadInput.Call(uintptr(self), uintptr(other), 1)
			defer attachThreadInput.Call(uintptr(self), uintptr(other), 0)
		}
	}
	setForegroundWindow.Call(uintptr(hwnd))
	bringWindowToTop.Call(uintptr(hwnd))
	now, _, _ := getForegroundWindow.Call()
	return now == uintptr(hwnd)
}
