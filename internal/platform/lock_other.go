//go:build !windows && !linux

package platform

// ScreenLocked is not implemented here yet.
func ScreenLocked() bool { return false }
