//go:build !(linux && cgo && gtk3 && !server)

package platform

// FollowDarkTheme is not needed here: the web view knows the system theme.
func FollowDarkTheme(onUI func(func())) {}
