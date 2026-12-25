package dismiss

import "testing"

func TestLeft(t *testing.T) {
	// One letter per look: h hidden, f in front, a visible but not in front.
	for looks, want := range map[string]int{
		"ffaa":    3,  // clicked outside
		"aaaaaa":  -1, // never got focus
		"faaaa":   -1, // lost it while opening
		"faffaf":  -1, // flickers
		"fafffaa": 6,
		"ffhaaaa": -1, // closed by Esc, then opening again
		"ffhffaa": 6,
	} {
		var w Watcher
		got := -1
		for i, look := range looks {
			if w.Left(look != 'h', look == 'f') {
				got = i
				break
			}
		}
		if got != want {
			t.Errorf("%s: left at %d, want %d", looks, got, want)
		}
	}
}
