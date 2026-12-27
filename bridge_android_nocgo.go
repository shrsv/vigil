//go:build android && !cgo

package main

// The app is always built with cgo (see bridge_android.go). This lets tools
// that only read the code, such as the binding generator, load the package.
func hostCall(string, string) string { return "" }
