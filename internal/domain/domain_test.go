package domain

import (
	"testing"
	"time"
)

var ist = time.FixedZone("IST", 5*3600+1800)

func at(h, m int) time.Time { return time.Date(2026, 12, 25, h, m, 0, 0, ist) }

func TestDaySlots(t *testing.T) {
	slots := DaySlots(at(12, 0), DefaultSettings())
	if len(slots) != 48 || !slots[0].Start.Equal(at(9, 0)) || !slots[47].End.Equal(at(21, 0)) {
		t.Fatalf("got %d slots, first %v", len(slots), slots[0])
	}
}

func TestPendingOnlyCountsEndedUnfilled(t *testing.T) {
	s := DefaultSettings()
	entries := []Entry{
		{SlotStart: at(9, 0).Unix(), DurationMin: 15, Text: "a"},
		{SlotStart: at(9, 15).Unix(), DurationMin: 15}, // cleared: still pending
	}
	got := Pending(at(9, 44), s, entries)
	if len(got) != 1 || !got[0].Start.Equal(at(9, 15)) {
		t.Fatalf("got %v", got)
	}
	if n := len(Pending(at(8, 0), s, nil)); n != 0 {
		t.Fatalf("before active hours: %d", n)
	}
}

func TestLongerEntryCoversShorterSlots(t *testing.T) {
	s := DefaultSettings()
	s.SlotMinutes = 15
	entries := []Entry{{SlotStart: at(9, 0).Unix(), DurationMin: 30, Conscious: Yes}}
	if got := Pending(at(9, 30), s, entries); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestValidate(t *testing.T) {
	if err := DefaultSettings().Validate(); err != nil {
		t.Fatal(err)
	}
	s := DefaultSettings()
	s.DayEndMin = s.DayStartMin
	if s.Validate() == nil {
		t.Fatal("want error")
	}
}

func TestRender(t *testing.T) {
	got := Render("{start}-{end} ({pending})", Slot{Start: at(9, 0), End: at(9, 15)}, 3)
	if got != "09:00-09:15 (3)" {
		t.Fatal(got)
	}
}
