// Package domain holds Vigil's platform-independent rules: slots, entries,
// settings and what counts as pending.
package domain

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Values of Entry.Conscious. Empty means not answered.
const (
	Yes    = "yes"
	KindOf = "kind_of"
	No     = "no"
)

func ValidConscious(v string) bool {
	return v == "" || v == Yes || v == KindOf || v == No
}

// Entry is what was recorded for one slot. Empty slots are never stored.
type Entry struct {
	SlotStart   int64  `json:"slotStart"` // unix seconds, UTC
	DurationMin int    `json:"durationMin"`
	Text        string `json:"text"`
	Conscious   string `json:"conscious"`
	UpdatedAt   int64  `json:"updatedAt"` // unix milliseconds
}

// Version is what a slot held before a sync or a later edit replaced it.
type Version struct {
	SlotStart  int64  `json:"slotStart"`
	Text       string `json:"text"`
	Conscious  string `json:"conscious"`
	UpdatedAt  int64  `json:"updatedAt"`  // unix milliseconds, when it was written
	ReplacedAt int64  `json:"replacedAt"` // unix milliseconds
}

// Lost returns the versions holding a text or an answer that now differs, the
// latest first. One that was only filled in further has lost nothing.
func Lost(now Entry, versions []Version) []Version {
	latest := slices.Clone(versions)
	slices.SortStableFunc(latest, func(a, b Version) int { return cmp.Compare(b.UpdatedAt, a.UpdatedAt) })
	var out []Version
	seen := map[[2]string]bool{}
	for _, v := range latest {
		key := [2]string{v.Text, v.Conscious}
		differs := (v.Text != "" && v.Text != now.Text) || (v.Conscious != "" && v.Conscious != now.Conscious)
		if differs && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

// Filled reports whether the entry records anything.
func (e Entry) Filled() bool { return e.Text != "" || e.Conscious != "" }

type Settings struct {
	SlotMinutes   int    `json:"slotMinutes"`
	DayStartMin   int    `json:"dayStartMin"` // minutes after local midnight
	DayEndMin     int    `json:"dayEndMin"`
	TargetSlots   int    `json:"targetSlots"` // denominator for stats
	Hotkey        string `json:"hotkey"`      // see platform.DoubleTapKeys
	Notifications bool   `json:"notifications"`
	Sound         bool   `json:"sound"`
	AutoUpdate    bool   `json:"autoUpdate"` // restart into new versions when idle
	Theme         string `json:"theme"`

	// DollarSlots shows slots as money: Yes is invested and No is lost.
	DollarSlots bool `json:"dollarSlots"`
	SlotDollars int  `json:"slotDollars"` // what one slot is worth, in USD
	// PriceHistory keeps what a slot was worth on earlier days.
	PriceHistory []PriceChange `json:"priceHistory,omitempty"`

	// Notification wording; see Variables for the {placeholders}.
	NotifyTitle      string `json:"notifyTitle"`
	NotifyBody       string `json:"notifyBody"`
	SummaryTitle     string `json:"summaryTitle"`
	ReplyPlaceholder string `json:"replyPlaceholder"`

	Tray TraySettings `json:"tray"`
}

// Themes.
const (
	SystemTheme = "system"
	LightTheme  = "light"
	DarkTheme   = "dark"
)

// Tray icon animations.
const (
	Blink = "blink"
	Pulse = "pulse"
	Still = "still"
)

type TraySettings struct {
	Animation    string `json:"animation"`
	SpeedMs      int    `json:"speedMs"`
	Seconds      int    `json:"seconds"` // 0 animates until Vigil is opened
	IdleColor    string `json:"idleColor"`
	PendingColor string `json:"pendingColor"`
	AlertColor   string `json:"alertColor"`
	ShowCount    bool   `json:"showCount"`
}

// MaxSlotDollars keeps a day's total readable.
const MaxSlotDollars = 1_000_000

// Dollars writes a whole amount of money, such as $1,250.
func Dollars(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return "$" + s
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// The title before it mentioned how the day is going.
const oldTitle = "{start}–{end}: what did you do?"

const defaultTitle = "{start}–{end}: what did you do? ({success} success so far today)"

// Upgrade moves untouched defaults of earlier versions to the current ones.
func (s *Settings) Upgrade() {
	if s.NotifyTitle == oldTitle {
		s.NotifyTitle = defaultTitle
	}
}

func DefaultSettings() Settings {
	return Settings{
		SlotMinutes:   15,
		DayStartMin:   9 * 60,
		DayEndMin:     21 * 60,
		TargetSlots:   40,
		Hotkey:        "rctrl",
		Notifications: true,
		Sound:         true,
		AutoUpdate:    true,
		Theme:         SystemTheme,
		SlotDollars:   50,

		NotifyTitle:      defaultTitle,
		NotifyBody:       "",
		SummaryTitle:     "{pending} slots pending",
		ReplyPlaceholder: "What did you do?",

		Tray: TraySettings{
			Animation:    Blink,
			SpeedMs:      500,
			Seconds:      10,
			IdleColor:    "#312E81",
			PendingColor: "#D97706",
			AlertColor:   "#E11D48",
			ShowCount:    true,
		},
	}
}

func (s Settings) Validate() error {
	switch s.SlotMinutes {
	case 5, 10, 15, 20, 30, 60:
	default:
		return errors.New("slot length must be 5, 10, 15, 20, 30 or 60 minutes")
	}
	if s.DayStartMin < 0 || s.DayEndMin > 24*60 || s.DayEndMin-s.DayStartMin < s.SlotMinutes {
		return errors.New("active hours must fit at least one slot within one day")
	}
	if s.TargetSlots < 1 {
		return errors.New("the daily goal must be at least 1 slot")
	}
	if s.SlotDollars < 1 || s.SlotDollars > MaxSlotDollars {
		return errors.New("a slot must be worth 1 to 1,000,000 dollars")
	}
	for _, c := range s.PriceHistory {
		if c.Dollars < 1 || c.Dollars > MaxSlotDollars {
			return errors.New("a slot must be worth 1 to 1,000,000 dollars")
		}
	}
	if strings.TrimSpace(s.NotifyTitle) == "" || strings.TrimSpace(s.SummaryTitle) == "" {
		return errors.New("notification titles cannot be empty")
	}
	if s.Theme != SystemTheme && s.Theme != LightTheme && s.Theme != DarkTheme {
		return errors.New("unknown theme")
	}
	t := s.Tray
	if t.Animation != Blink && t.Animation != Pulse && t.Animation != Still {
		return errors.New("unknown tray animation")
	}
	if t.SpeedMs < 100 || t.SpeedMs > 3000 {
		return errors.New("animation speed must be 100 to 3000 ms")
	}
	if t.Seconds < 0 || t.Seconds > 600 {
		return errors.New("animation length must be 0 to 600 seconds")
	}
	for _, c := range []string{t.IdleColor, t.PendingColor, t.AlertColor} {
		if !hexColor.MatchString(c) {
			return errors.New("colours must look like #4F46E5")
		}
	}
	return nil
}

type Slot struct {
	Start time.Time
	End   time.Time
}

// DaySlots returns the active-hours slots of the local day containing day.
func DaySlots(day time.Time, s Settings) []Slot {
	y, m, d := day.Date()
	at := func(min int) time.Time { return time.Date(y, m, d, 0, min, 0, 0, day.Location()) }
	var out []Slot
	for min := s.DayStartMin; min+s.SlotMinutes <= s.DayEndMin; min += s.SlotMinutes {
		out = append(out, Slot{Start: at(min), End: at(min + s.SlotMinutes)})
	}
	return out
}

// AllSlots returns the slots of the whole local day, on the same boundaries as
// the active-hours ones.
func AllSlots(day time.Time, s Settings) []Slot {
	s.DayStartMin, s.DayEndMin = s.DayStartMin%s.SlotMinutes, 24*60
	return DaySlots(day, s)
}

// Covering returns the entry whose recorded time span contains t. Matching on
// the span keeps old entries valid after the slot length is changed.
func Covering(entries []Entry, t time.Time) (Entry, bool) {
	u := t.Unix()
	for _, e := range entries {
		if e.Filled() && u >= e.SlotStart && u < e.SlotStart+int64(e.DurationMin)*60 {
			return e, true
		}
	}
	return Entry{}, false
}

// AskingDay is the day whose slots Vigil asks about at now. A last slot that
// ends at midnight ends on the next day, so for one slot length after midnight
// this is still the day before.
func AskingDay(now time.Time, s Settings) time.Time {
	y, m, d := now.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	if s.DayEndMin == 24*60 && now.Sub(midnight) < time.Duration(s.SlotMinutes)*time.Minute {
		return midnight.AddDate(0, 0, -1)
	}
	return now
}

// Pending returns the slots of the asking day that have ended and have nothing recorded.
func Pending(now time.Time, s Settings, entries []Entry) []Slot {
	var out []Slot
	for _, slot := range DaySlots(AskingDay(now, s), s) {
		if slot.End.After(now) {
			break
		}
		if _, ok := Covering(entries, slot.Start); !ok {
			out = append(out, slot)
		}
	}
	return out
}

// LastEnded returns the asking day's most recently ended slot.
func LastEnded(now time.Time, s Settings) (Slot, bool) {
	var last Slot
	found := false
	for _, slot := range DaySlots(AskingDay(now, s), s) {
		if slot.End.After(now) {
			break
		}
		last, found = slot, true
	}
	return last, found
}
