package scheduler

import (
	"testing"
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

func at(h, m int) time.Time { return time.Date(2026, 12, 25, h, m, 0, 0, time.UTC) }

func TestPromptsOncePerSlot(t *testing.T) {
	var s Scheduler
	set := domain.DefaultSettings()
	if a := s.Step(at(9, 15), set, nil, false, false); a.Kind != Prompt {
		t.Fatalf("first: %+v", a)
	}
	if a := s.Step(at(9, 16), set, nil, false, false); a.Kind != None {
		t.Fatalf("repeat: %+v", a)
	}
	if a := s.Step(at(9, 30), set, nil, false, false); a.Kind != Prompt || a.Pending != 2 {
		t.Fatalf("next: %+v", a)
	}
}

func TestSummaryAfterSleepAndLock(t *testing.T) {
	var s Scheduler
	set := domain.DefaultSettings()
	s.Step(at(9, 15), set, nil, false, false)
	if a := s.Step(at(11, 0), set, nil, false, false); a.Kind != Summary || a.Pending != 8 {
		t.Fatalf("sleep: %+v", a)
	}
	if a := s.Step(at(11, 15), set, nil, true, false); a.Kind != None {
		t.Fatalf("locked: %+v", a)
	}
	if a := s.Step(at(11, 16), set, nil, false, false); a.Kind != Summary {
		t.Fatalf("unlock: %+v", a)
	}
}

func TestLockedPastEndOfDayStillSummarises(t *testing.T) {
	var s Scheduler
	set := domain.DefaultSettings()
	s.Step(at(20, 30), set, nil, false, false)
	s.Step(at(21, 0), set, nil, true, false)
	if a := s.Step(at(22, 0), set, nil, false, false); a.Kind != Summary {
		t.Fatalf("got %+v", a)
	}
}

func TestMutedAndFilledStayQuiet(t *testing.T) {
	var s Scheduler
	set := domain.DefaultSettings()
	if a := s.Step(at(9, 15), set, nil, false, true); a.Kind != None {
		t.Fatalf("muted: %+v", a)
	}
	entries := []domain.Entry{
		{SlotStart: at(9, 0).Unix(), DurationMin: 30, Text: "x"},
	}
	if a := s.Step(at(9, 30), set, entries, false, false); a.Kind != None {
		t.Fatalf("filled: %+v", a)
	}
}

func TestPromptsForTheSlotEndingAtMidnight(t *testing.T) {
	var s Scheduler
	set := domain.DefaultSettings()
	set.DayEndMin = 24 * 60
	s.Step(at(23, 45), set, nil, false, false)
	if a := s.Step(at(24, 0), set, nil, false, false); a.Kind != Prompt || !a.Slot.End.Equal(at(24, 0)) {
		t.Fatalf("got %+v", a)
	}
}

func TestNextEnd(t *testing.T) {
	set := domain.DefaultSettings()
	set.DayEndMin = 24 * 60
	day := time.Date(2026, 3, 10, 0, 0, 0, 0, time.Local)
	for now, want := range map[time.Duration]time.Duration{
		8 * time.Hour:                 9*time.Hour + 15*time.Minute, // before the day starts
		9*time.Hour + 15*time.Minute:  9*time.Hour + 30*time.Minute, // exactly at an end
		23*time.Hour + 50*time.Minute: 24 * time.Hour,               // the midnight slot
		24*time.Hour + 1*time.Minute:  33*time.Hour + 15*time.Minute,
	} {
		got, ok := NextEnd(day.Add(now), set)
		if !ok || !got.Equal(day.Add(want)) {
			t.Errorf("NextEnd(%v) = %v, want %v", now, got, day.Add(want))
		}
	}
}
