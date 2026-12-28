package domain

import (
	"cmp"
	"slices"
	"time"
)

// PriceChange is the price of a slot from a day on.
type PriceChange struct {
	From    string `json:"from"` // local date, 2006-01-02
	Dollars int    `json:"dollars"`
}

// maxPriceChanges keeps the settings within what the server accepts.
const maxPriceChanges = 120

// PriceOn is what a slot was worth on a day: the last price set on that day or
// before it. Days older than the history take its first price.
func (s Settings) PriceOn(day time.Time) int {
	if len(s.PriceHistory) == 0 {
		return s.SlotDollars
	}
	date, price := day.Format(time.DateOnly), s.PriceHistory[0].Dollars
	for _, c := range s.PriceHistory {
		if c.From > date {
			break
		}
		price = c.Dollars
	}
	return price
}

// RecordPrice notes the current price as today's. Earlier days keep theirs.
func (s *Settings) RecordPrice(now time.Time) {
	if !s.DollarSlots {
		return
	}
	today := now.Format(time.DateOnly)
	h := slices.Clone(s.PriceHistory)
	switch n := len(h); {
	case n > 0 && h[n-1].Dollars == s.SlotDollars:
		return
	// A date after today comes from a computer in a time zone ahead.
	case n > 0 && h[n-1].From >= today:
		h[n-1].Dollars = s.SlotDollars
	default:
		h = append(h, PriceChange{From: today, Dollars: s.SlotDollars})
	}
	s.PriceHistory = h[max(0, len(h)-maxPriceChanges):]
}

// MergePrices adds the days that only other knows about, so that settings
// saved on a computer that was behind do not reprice the past.
func (s *Settings) MergePrices(other []PriceChange) {
	h := slices.Clone(s.PriceHistory)
	for _, c := range other {
		if !slices.ContainsFunc(s.PriceHistory, func(have PriceChange) bool { return have.From == c.From }) {
			h = append(h, c)
		}
	}
	slices.SortFunc(h, func(a, b PriceChange) int { return cmp.Compare(a.From, b.From) })
	s.PriceHistory = h[max(0, len(h)-maxPriceChanges):]
}

// Tally counts the answers of one local day, an entry at a time. An entry is
// one DollarSlot however the day is now divided, so past totals stay put.
func Tally(day time.Time, entries []Entry) (yes, kindOf, no int) {
	date := day.Format(time.DateOnly)
	for _, e := range entries {
		if time.Unix(e.SlotStart, 0).In(day.Location()).Format(time.DateOnly) != date {
			continue
		}
		switch e.Conscious {
		case Yes:
			yes++
		case KindOf:
			kindOf++
		case No:
			no++
		}
	}
	return
}
