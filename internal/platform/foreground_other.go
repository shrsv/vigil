//go:build !windows && !(linux && cgo && gtk3 && !server)

package platform

import "unsafe"

// ForceForeground is not needed here, or not possible.
func ForceForeground(window unsafe.Pointer) bool { return true }
