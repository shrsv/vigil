//go:build !windows

package platform

import "unsafe"

// WatchDoubleTap is not implemented here yet.
func WatchDoubleTap(key string, fn func()) (stop func(), err error) {
	return nil, ErrUnsupported
}

// ScreenLocked is not implemented here yet.
func ScreenLocked() bool { return false }

// ForceForeground is not needed here.
func ForceForeground(hwnd unsafe.Pointer) bool { return true }
