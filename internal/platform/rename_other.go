//go:build !windows

package platform

// LeaveLegacyExeName is only needed on Windows.
func LeaveLegacyExeName() (bool, error) { return false, nil }
