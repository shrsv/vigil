package platform

import "testing"

func TestDoubleTap(t *testing.T) {
	const rctrl, c = 0xA3, 0x43
	type ev struct {
		vk   uint32
		down bool
		ms   int64
	}
	cases := []struct {
		name string
		evs  []ev
		want bool
	}{
		{"two taps", []ev{{rctrl, true, 0}, {rctrl, false, 80}, {rctrl, true, 200}, {rctrl, false, 260}}, true},
		{"too slow", []ev{{rctrl, true, 0}, {rctrl, false, 80}, {rctrl, true, 600}, {rctrl, false, 660}}, false},
		{"ctrl+c then tap", []ev{{rctrl, true, 0}, {c, true, 50}, {c, false, 90}, {rctrl, false, 120}, {rctrl, true, 200}, {rctrl, false, 260}}, false},
		{"typing between", []ev{{rctrl, true, 0}, {rctrl, false, 80}, {c, true, 100}, {c, false, 120}, {rctrl, true, 200}, {rctrl, false, 260}}, false},
		{"held", []ev{{rctrl, true, 0}, {rctrl, true, 100}, {rctrl, false, 500}, {rctrl, true, 550}, {rctrl, false, 600}}, false},
	}
	for _, tc := range cases {
		d := TapDetector{Keys: DoubleTapKeys["rctrl"]}
		got := false
		for _, e := range tc.evs {
			got = d.Feed(e.vk, e.down, e.ms) || got
		}
		if got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}
}
