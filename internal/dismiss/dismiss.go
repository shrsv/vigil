// Package dismiss decides when a pop-up window has been left and should close.
package dismiss

// settled is how many looks in a row must agree. A window that is still opening
// can gain and lose focus for a moment, which must not close it.
const settled = 2

// Watcher is shown, every so often, whether the window is visible and whether
// it is the one in front.
type Watcher struct {
	held, away int
	armed      bool
}

// Left reports that the window had focus, and now something else does.
func (w *Watcher) Left(visible, focused bool) bool {
	switch {
	case !visible:
		*w = Watcher{}
	case focused:
		w.held++
		w.away = 0
		w.armed = w.armed || w.held >= settled
	default:
		w.held = 0
		w.away++
		if w.armed && w.away >= settled {
			*w = Watcher{}
			return true
		}
	}
	return false
}
