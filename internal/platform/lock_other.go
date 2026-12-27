//go:build (!windows && !linux) || android

package platform

// ScreenLocked is not implemented here yet.
func ScreenLocked() bool { return false }
