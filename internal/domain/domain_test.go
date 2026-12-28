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
	for theme, ok := range map[string]bool{SystemTheme: true, LightTheme: true, DarkTheme: true, "": false, "blue": false} {
		s := DefaultSettings()
		s.Theme = theme
		if (s.Validate() == nil) != ok {
			t.Errorf("theme %q: valid should be %v", theme, ok)
		}
	}
}

func TestRender(t *testing.T) {
	s := DefaultSettings()
	entries := []Entry{
		{SlotStart: at(9, 0).Unix(), DurationMin: 15, Text: "email", Conscious: Yes},
		{SlotStart: at(9, 30).Unix(), DurationMin: 15, Text: "design", Conscious: KindOf},
	}
	// 9:45-10:00 just ended and is being asked about; 9:15 was missed.
	v := Values(at(10, 0), s, entries, Slot{Start: at(9, 45), End: at(10, 0)})
	got := Render("{start}-{end} {success} {score} {miss_rate} {fill_rate} {pending} {elapsed}/{total} {streak} {last} {nope}", v)
	want := "09:45-10:00 33% 50% 33% 67% 2 4/48 0 design {nope}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	empty := Values(at(9, 15), s, nil, Slot{Start: at(9, 0), End: at(9, 15)})
	if empty["success"] != "0%" || empty["miss_rate"] != "0%" {
		t.Fatalf("got %v", empty)
	}
	for _, variable := range Variables {
		if _, ok := v[variable.Name]; !ok {
			t.Errorf("{%s} is listed but never filled", variable.Name)
		}
	}
}

func TestAllSlots(t *testing.T) {
	s := DefaultSettings()
	day := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	all := AllSlots(day, s)
	if len(all) != 96 || all[0].Start.Hour() != 0 || all[95].End.Day() != 11 {
		t.Fatalf("got %d slots from %v to %v", len(all), all[0].Start, all[len(all)-1].End)
	}
	s.DayStartMin = 9*60 + 10 // boundaries follow the start of the day
	if first := AllSlots(day, s)[0].Start; first.Minute() != 10 {
		t.Fatalf("misaligned: %v", first)
	}
}

func TestLastSlotEndingAtMidnightIsAskedAbout(t *testing.T) {
	s := DefaultSettings()
	s.DayEndMin = 24 * 60
	now := at(0, 0).AddDate(0, 0, 1)
	last, ok := LastEnded(now, s)
	if !ok || !last.End.Equal(now) || !last.Start.Equal(at(23, 45)) {
		t.Fatalf("got %v %v", last, ok)
	}
	entries := []Entry{{SlotStart: at(23, 45).Unix(), DurationMin: 15, Conscious: Yes}}
	v := Values(now, s, entries, last)
	if v["yes"] != "1" || v["date"] != "25 December" {
		t.Fatalf("got %v", v)
	}
	if _, ok := LastEnded(now.Add(15*time.Minute), s); ok {
		t.Fatal("yesterday is over after one slot length")
	}
}

func TestDollarSlots(t *testing.T) {
	s := DefaultSettings()
	if s.DollarSlots || s.SlotDollars != 50 {
		t.Fatalf("DollarSlots must be off, at 50: %v %d", s.DollarSlots, s.SlotDollars)
	}
	s.SlotDollars = 400
	entries := []Entry{
		{SlotStart: at(9, 0).Unix(), DurationMin: 45, Conscious: Yes},
		{SlotStart: at(9, 45).Unix(), DurationMin: 15, Conscious: No},
	}
	v := Values(at(10, 0), s, entries, Slot{Start: at(9, 45), End: at(10, 0)})
	if v["invested_dollars"] != "$400" || v["lost_dollars"] != "$400" {
		t.Fatalf("got %s invested, %s lost", v["invested_dollars"], v["lost_dollars"])
	}
	for n, want := range map[int]string{0: "$0", 999: "$999", 1000: "$1,000", 96_000_000: "$96,000,000"} {
		if got := Dollars(n); got != want {
			t.Errorf("Dollars(%d) = %s, want %s", n, got, want)
		}
	}
	s.SlotDollars = 0
	if s.Validate() == nil {
		t.Fatal("a slot worth nothing was accepted")
	}
}

func TestPriceHistory(t *testing.T) {
	s := DefaultSettings()
	s.RecordPrice(at(9, 0))
	if len(s.PriceHistory) != 0 {
		t.Fatal("recorded while off")
	}
	day := func(n int) time.Time { return at(9, 0).AddDate(0, 0, n) }
	set := func(n, dollars int) {
		s.DollarSlots, s.SlotDollars = true, dollars
		s.RecordPrice(day(n))
	}
	set(0, 50)
	set(0, 60) // corrected the same day
	set(3, 100)
	set(3, 80) // the last of the day counts
	set(5, 80) // unchanged
	for n, want := range map[int]int{-30: 60, 0: 60, 2: 60, 3: 80, 9: 80} {
		if got := s.PriceOn(day(n)); got != want {
			t.Errorf("day %d: %d, want %d", n, got, want)
		}
	}
	if len(s.PriceHistory) != 2 {
		t.Fatalf("got %v", s.PriceHistory)
	}
	behind := DefaultSettings()
	behind.MergePrices(s.PriceHistory)
	if behind.PriceOn(day(1)) != 60 || behind.PriceOn(day(4)) != 80 {
		t.Fatalf("merged %v", behind.PriceHistory)
	}
}

func TestTallyCountsEntries(t *testing.T) {
	entries := []Entry{
		{SlotStart: at(9, 0).Unix(), DurationMin: 30, Conscious: Yes},
		{SlotStart: at(9, 30).Unix(), DurationMin: 15, Conscious: No},
		{SlotStart: at(9, 0).AddDate(0, 0, -1).Unix(), DurationMin: 15, Conscious: Yes},
	}
	if yes, kindOf, no := Tally(at(12, 0), entries); yes != 1 || kindOf != 0 || no != 1 {
		t.Fatal(yes, kindOf, no)
	}
}
