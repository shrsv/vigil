//go:build linux && cgo && !android

package platform

import "testing"

func TestVirtualKeyFeedsDetector(t *testing.T) {
	const ctrlR, ctrlL, letterC = 0xffe4, 0xffe3, 0x63
	taps := func(keys ...uint64) bool {
		d := TapDetector{Keys: DoubleTapKeys["rctrl"]}
		hit, ms := false, int64(1000)
		for _, k := range keys {
			d.Feed(virtualKey(k), true, ms)
			hit = d.Feed(virtualKey(k), false, ms+50) || hit
			ms += 150
		}
		return hit
	}
	if !taps(ctrlR, ctrlR) {
		t.Error("two taps of Right Ctrl were missed")
	}
	if taps(ctrlR, letterC, ctrlR) || taps(ctrlL, ctrlL) || taps(ctrlR) {
		t.Error("something other than two taps of Right Ctrl was accepted")
	}
	for name, codes := range DoubleTapKeys {
		for _, code := range codes {
			found := false
			for sym := uint64(0xffe1); sym <= 0xffe4; sym++ {
				found = found || virtualKey(sym) == code
			}
			if !found {
				t.Errorf("%s: no keysym gives %#x", name, code)
			}
		}
	}
}
