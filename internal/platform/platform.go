// Package platform is the only place with operating-system specific code.
package platform

import (
	"errors"
	"slices"
)

// ErrUnsupported is returned where a feature has no implementation yet.
var ErrUnsupported = errors.New("not supported on this platform")

// DoubleTapKeys are the values accepted by WatchDoubleTap, mapped to Windows
// virtual-key codes.
var DoubleTapKeys = map[string][]uint32{
	"rctrl": {0xA3},
	"lctrl": {0xA2},
	"ctrl":  {0xA2, 0xA3},
	"shift": {0xA0, 0xA1},
}

const (
	maxHoldMs = 300 // a longer press is a modifier being held, not a tap
	maxGapMs  = 400 // release of the first tap to press of the second
)

// TapDetector recognises two clean taps of one key: nothing else pressed in
// between, neither press held long.
type TapDetector struct {
	Keys []uint32

	key     uint32 // key currently tracked
	down    bool
	downAt  int64
	firstUp int64 // release time of a completed first tap, 0 if none
	spoiled bool
}

// Feed takes one key event and reports whether it completed a double tap.
// Only whether a key is one of Keys matters; other keys are never retained.
func (d *TapDetector) Feed(vk uint32, down bool, ms int64) bool {
	if !slices.Contains(d.Keys, vk) {
		d.firstUp = 0
		d.spoiled = d.down
		return false
	}
	if down {
		if d.down {
			return false // auto-repeat
		}
		if d.firstUp != 0 && (vk != d.key || ms-d.firstUp > maxGapMs) {
			d.firstUp = 0
		}
		d.key, d.down, d.downAt, d.spoiled = vk, true, ms, false
		return false
	}
	if !d.down || vk != d.key {
		return false
	}
	d.down = false
	if d.spoiled || ms-d.downAt > maxHoldMs {
		d.firstUp = 0
		return false
	}
	if d.firstUp != 0 {
		d.firstUp = 0
		return true
	}
	d.firstUp = ms
	return false
}
