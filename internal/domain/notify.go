package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Variable is a placeholder that notification wording may use.
type Variable struct {
	Name string `json:"name"`
	Help string `json:"help"`
}

// Variables lists every placeholder, in the order Settings shows them.
var Variables = []Variable{
	{"start", "When the slot started"},
	{"end", "When it ended"},
	{"weekday", "Day of the week"},
	{"date", "Today's date"},
	{"success", "Yes, as a share of the slots so far"},
	{"score", "Like success, with Kind of counting half"},
	{"kindof_rate", "Kind of, as a share of the slots so far"},
	{"no_rate", "No, as a share of the slots so far"},
	{"miss_rate", "Left empty, as a share of the slots so far"},
	{"fill_rate", "Filled in, as a share of the slots so far"},
	{"yes", "Number of Yes today"},
	{"kindof", "Number of Kind of today"},
	{"no", "Number of No today"},
	{"invested_dollars", "Dollars invested today: Yes, at your price per slot"},
	{"lost_dollars", "Dollars lost today: No, at your price per slot"},
	{"filled", "Slots filled in today"},
	{"pending", "Slots waiting to be filled in"},
	{"elapsed", "Slots that have ended"},
	{"left", "Slots still to come"},
	{"total", "Slots in your day"},
	{"target", "Your daily goal of Yes slots"},
	{"target_progress", "Yes as a share of your daily goal"},
	{"streak", "Yes answers in a row, most recent first"},
	{"last", "The last thing you wrote today"},
}

// Values fills every variable for a notification about slot. Only the active
// hours count. A slot that has nothing recorded yet and is the one being asked
// about does not count against the rates.
func Values(now time.Time, s Settings, entries []Entry, slot Slot) map[string]string {
	var yes, kindOf, no, filled, elapsed, scored, left, streak int
	last := ""
	day := AskingDay(now, s)
	all := DaySlots(day, s)
	for _, sl := range all {
		e, ok := Covering(entries, sl.Start)
		if ok {
			filled++
			switch e.Conscious {
			case Yes:
				yes++
			case KindOf:
				kindOf++
			case No:
				no++
			}
			if e.Text != "" {
				last = e.Text
			}
		}
		if sl.End.After(now) {
			left++
			continue
		}
		elapsed++
		if !ok && sl.Start.Equal(slot.Start) {
			continue
		}
		scored++
		if e.Conscious == Yes {
			streak++
		} else {
			streak = 0
		}
	}
	invested, _, lost := Tally(day, entries)
	share := func(n float64, of int) string {
		if of == 0 {
			return "0%"
		}
		// Answers given ahead of time must not push a rate past 100%.
		return fmt.Sprintf("%.0f%%", min(100, 100*n/float64(of)))
	}
	missed := 0
	for _, sl := range all {
		if !sl.End.After(now) && !(sl.Start.Equal(slot.Start)) {
			if _, ok := Covering(entries, sl.Start); !ok {
				missed++
			}
		}
	}
	n := strconv.Itoa
	return map[string]string{
		"start": slot.Start.Format("15:04"), "end": slot.End.Format("15:04"),
		"weekday": day.Format("Monday"), "date": day.Format("2 January"),
		"success":     share(float64(yes), scored),
		"score":       share(float64(yes)+float64(kindOf)/2, scored),
		"kindof_rate": share(float64(kindOf), scored),
		"no_rate":     share(float64(no), scored),
		"miss_rate":   share(float64(missed), scored),
		"fill_rate":   share(float64(scored-missed), scored),
		"yes":         n(yes), "kindof": n(kindOf), "no": n(no),
		"invested_dollars": Dollars(invested * s.PriceOn(day)),
		"lost_dollars":     Dollars(lost * s.PriceOn(day)),
		"filled":           n(filled), "pending": n(len(Pending(now, s, entries))),
		"elapsed": n(elapsed), "left": n(left), "total": n(len(all)),
		"target": n(s.TargetSlots), "target_progress": share(float64(yes), s.TargetSlots),
		"streak": n(streak), "last": last,
	}
}

// Render replaces {name} placeholders. Unknown ones are left as typed.
func Render(template string, values map[string]string) string {
	pairs := make([]string, 0, 2*len(values))
	for name, v := range values {
		pairs = append(pairs, "{"+name+"}", v)
	}
	return strings.NewReplacer(pairs...).Replace(template)
}
