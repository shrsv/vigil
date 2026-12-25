//go:build windows

package platform

import (
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	setWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	callNextHookEx      = user32.NewProc("CallNextHookEx")
	unhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	getMessage          = user32.NewProc("GetMessageW")
	postThreadMessage   = user32.NewProc("PostThreadMessageW")
	openInputDesktop    = user32.NewProc("OpenInputDesktop")
	closeDesktop        = user32.NewProc("CloseDesktop")
)

const (
	whKeyboardLL  = 13
	wmKeyDown     = 0x0100
	wmSysKeyDown  = 0x0104
	wmQuit        = 0x0012
	desktopSwitch = 0x0100
)

type kbdHook struct {
	vkCode, scanCode, flags, time uint32
	extraInfo                     uintptr
}

// Hooks are installed one at a time, so one callback serves them all.
var (
	detector *TapDetector
	onTap    func()
	hookProc = windows.NewCallback(func(code int, wparam uintptr, k *kbdHook) uintptr {
		if code >= 0 && detector != nil {
			down := wparam == wmKeyDown || wparam == wmSysKeyDown
			if detector.Feed(k.vkCode, down, time.Now().UnixMilli()) {
				go onTap() // the hook must return quickly
			}
		}
		r, _, _ := callNextHookEx.Call(0, uintptr(code), wparam, uintptr(unsafe.Pointer(k)))
		return r
	})
)

// WatchDoubleTap calls fn whenever key (see DoubleTapKeys) is tapped twice in
// any application. Only one watch may be active; call stop before another.
func WatchDoubleTap(key string, fn func()) (stop func(), err error) {
	keys, ok := DoubleTapKeys[key]
	if !ok {
		return nil, ErrUnsupported
	}
	ready := make(chan error)
	done := make(chan struct{})
	var thread uint32
	go func() {
		// A low-level hook is delivered to the installing thread's queue.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		detector, onTap = &TapDetector{Keys: keys}, fn
		thread = windows.GetCurrentThreadId()
		hook, _, err := setWindowsHookEx.Call(whKeyboardLL, hookProc, 0, 0)
		if hook == 0 {
			ready <- err
			return
		}
		defer unhookWindowsHookEx.Call(hook)
		ready <- nil
		var msg [64]byte // MSG, contents unused
		for {
			r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
		}
	}()
	if err := <-ready; err != nil {
		return nil, err
	}
	return func() {
		postThreadMessage.Call(uintptr(thread), wmQuit, 0, 0)
		<-done
	}, nil
}

// ScreenLocked reports whether the interactive desktop is unavailable.
func ScreenLocked() bool {
	h, _, _ := openInputDesktop.Call(0, 0, desktopSwitch)
	if h == 0 {
		return true
	}
	closeDesktop.Call(h)
	return false
}
