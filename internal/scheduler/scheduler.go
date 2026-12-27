// Package scheduler decides when to prompt. It is polled with the wall clock
// rather than sleeping until the next slot, so suspend and resume are safe.
package scheduler

import (
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

type Kind int

const (
	None    Kind = iota
	Prompt       // one slot just ended
	Summary      // several slots piled up (locked, asleep or just started)
)

type Action struct {
	Kind    Kind
	Slot    domain.Slot // the latest pending slot
	Pending int
}

type Scheduler struct {
	seen   time.Time // end of the last slot already handled
	missed bool      // a slot ended while the screen was locked
}

// Step is called every few seconds.
func (s *Scheduler) Step(now time.Time, set domain.Settings, entries []domain.Entry, locked, muted bool) Action {
	last, ok := domain.LastEnded(now, set)
	if !ok || !last.End.After(s.seen) {
		if locked || !s.missed {
			return Action{}
		}
		// Unlocked after the day's last slot ended behind the lock screen.
		if !ok {
			s.missed = false
			return Action{}
		}
	}
	if locked {
		s.seen, s.missed = last.End, true
		return Action{}
	}
	first := s.seen.IsZero()
	piledUp := first || s.missed || last.End.Sub(s.seen) > last.End.Sub(last.Start)
	s.seen, s.missed = last.End, false

	pending := domain.Pending(now, set, entries)
	if muted || len(pending) == 0 {
		return Action{}
	}
	latest := pending[len(pending)-1]
	if piledUp && len(pending) > 1 {
		return Action{Kind: Summary, Slot: latest, Pending: len(pending)}
	}
	if !latest.Start.Equal(last.Start) {
		return Action{}
	}
	return Action{Kind: Prompt, Slot: latest, Pending: len(pending)}
}

// Seen is the end of the last slot handled, for a caller that is restarted
// between steps and has to keep it.
func (s *Scheduler) Seen() time.Time { return s.seen }

// Resume continues from a saved Seen.
func Resume(seen time.Time) Scheduler { return Scheduler{seen: seen} }

// NextEnd is when the next active slot after now ends.
func NextEnd(now time.Time, set domain.Settings) (time.Time, bool) {
	// Yesterday first: its last slot may end at today's midnight.
	for day := -1; day <= 1; day++ {
		for _, slot := range domain.DaySlots(now.AddDate(0, 0, day), set) {
			if slot.End.After(now) {
				return slot.End, true
			}
		}
	}
	return time.Time{}, false
}
