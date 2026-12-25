//go:build !windows && !(linux && cgo)

package platform

// WatchDoubleTap is not implemented here.
func WatchDoubleTap(key string, fn func()) (stop func(), err error) {
	return nil, ErrUnsupported
}
