// Package mobile decides what a phone should do when the system wakes Vigil: a
// phone cannot keep a timer running, so each alarm, notification button or
// restart is handled on its own and answered with a Plan for the host to carry
// out.
package mobile

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/scheduler"
	"github.com/shrsv/vigil/internal/store"
)

// Events the host reports.
const (
	Alarm   = "alarm"   // the alarm of the last Plan fired
	Answer  = "answer"  // a notification button; payload is an AnswerPayload
	Refresh = "refresh" // boot, update, clock or settings change
)

// TestSlot marks the sample notification of Settings, which records nothing.
const TestSlot = -1

const (
	seenKey = "mobileSeen"
	logKey  = "alarmLog"
	logSize = 200
	// The host has about ten seconds to answer a broadcast.
	syncTimeout = 4 * time.Second
)

// Note is one notification. Its tag replaces an earlier one with the same tag.
type Note struct {
	Tag     string `json:"tag"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Slot    int64  `json:"slot"`    // unix seconds; 0 for a summary
	Actions bool   `json:"actions"` // show Yes, Kind of and No
	Silent  bool   `json:"silent"`
}

// Plan is what the host has to do.
type Plan struct {
	NextAlarm int64    `json:"nextAlarm"` // unix milliseconds; 0 cancels the alarm
	Post      []Note   `json:"post"`
	Cancel    []string `json:"cancel"`
}

type AnswerPayload struct {
	Slot      int64  `json:"slot"`
	Conscious string `json:"conscious"`
}

// LogEntry records one alarm, to tell apart "the phone did not wake Vigil" from
// "there was nothing to ask". It holds nothing the user wrote.
type LogEntry struct {
	Due    int64  `json:"due"`   // unix milliseconds
	Fired  int64  `json:"fired"` // unix milliseconds
	Result string `json:"result"`
}

// Core is the database, and how to sync it.
type Core struct {
	Store *store.Store
	Sync  func(context.Context) error // nil when there is nothing to sync with
}

const (
	summaryTag = "summary"
	summarySub = "Tap to fill them in."
)

// Tag names the notification of a slot.
func Tag(slot int64) string { return "slot-" + strconv.FormatInt(slot, 10) }

// Handle deals with one event and returns the resulting Plan.
func (c Core) Handle(ctx context.Context, now time.Time, event, payload string) (Plan, error) {
	plan := Plan{Post: []Note{}, Cancel: []string{}}
	switch event {
	case Answer:
		var a AnswerPayload
		if err := json.Unmarshal([]byte(payload), &a); err != nil {
			return plan, fmt.Errorf("answer: %w", err)
		}
		plan.Cancel = append(plan.Cancel, Tag(a.Slot))
		if a.Slot > 0 {
			// Fetch first: an answer must not replace text typed elsewhere
			// that this phone has not seen.
			c.sync(ctx)
			if err := c.Store.PatchSlot(a.Slot, nil, &a.Conscious); err != nil {
				return plan, err
			}
		}
		c.sync(ctx)
	case Alarm:
		// Sync first, so a slot filled in elsewhere is not asked about.
		c.sync(ctx)
		due, _ := strconv.ParseInt(payload, 10, 64)
		note, result, err := c.ask(now, due)
		if err != nil {
			return plan, err
		}
		if note != nil {
			plan.Post = append(plan.Post, *note)
		}
		c.record(LogEntry{Due: due, Fired: now.UnixMilli(), Result: result})
	case Refresh:
	default:
		return plan, fmt.Errorf("unknown event %q", event)
	}
	return c.finish(now, plan)
}

// ask decides what a slot alarm, set for due, should show.
func (c Core) ask(now time.Time, due int64) (*Note, string, error) {
	set, err := c.Store.Settings()
	if err != nil {
		return nil, "", err
	}
	entries, err := c.Store.Recent(now)
	if err != nil {
		return nil, "", err
	}
	var seen int64
	if err := c.Store.Get(seenKey, &seen); err != nil {
		return nil, "", err
	}
	var last time.Time
	if seen > 0 {
		last = time.Unix(seen, 0)
	} else if slot, ok := domain.LastEnded(now, set); ok && slot.End.UnixMilli() == due {
		// The first alarm, on time: ask about its slot. A backlog from before
		// the app was installed is not a reason to show a summary instead.
		last = slot.Start
	}
	sched := scheduler.Resume(last)
	action := sched.Step(now, set, entries, false, !set.Notifications)
	if at := sched.Seen(); !at.IsZero() {
		if err := c.Store.Put(seenKey, at.Unix()); err != nil {
			return nil, "", err
		}
	}
	switch action.Kind {
	case scheduler.Prompt:
		note := Prompt(set, domain.Values(now, set, entries, action.Slot), action.Slot.Start.Unix())
		return &note, "asked", nil
	case scheduler.Summary:
		return &Note{
			Tag:    summaryTag,
			Title:  domain.Render(set.SummaryTitle, domain.Values(now, set, entries, action.Slot)),
			Body:   summarySub,
			Silent: !set.Sound,
		}, "summary", nil
	}
	return nil, "nothing to ask", nil
}

// Prompt words the question about the slot that starts at id.
func Prompt(set domain.Settings, values map[string]string, id int64) Note {
	return Note{
		Tag:     Tag(id),
		Title:   domain.Render(set.NotifyTitle, values),
		Body:    domain.Render(set.NotifyBody, values),
		Slot:    id,
		Actions: true,
		Silent:  !set.Sound,
	}
}

// finish sets the next alarm and withdraws questions that have been answered.
func (c Core) finish(now time.Time, plan Plan) (Plan, error) {
	set, err := c.Store.Settings()
	if err != nil {
		return plan, err
	}
	entries, err := c.Store.Recent(now)
	if err != nil {
		return plan, err
	}
	for _, e := range entries {
		if e.Filled() {
			plan.Cancel = append(plan.Cancel, Tag(e.SlotStart))
		}
	}
	if len(domain.Pending(now, set, entries)) == 0 {
		plan.Cancel = append(plan.Cancel, summaryTag)
	}
	if next, ok := scheduler.NextEnd(now, set); ok && set.Notifications {
		plan.NextAlarm = next.UnixMilli()
	}
	return plan, nil
}

func (c Core) sync(ctx context.Context) {
	if c.Sync == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	if err := c.Sync(ctx); err != nil {
		log.Printf("sync: %v", err)
	}
}

func (c Core) record(entry LogEntry) {
	entries, err := c.Log()
	if err == nil {
		entries = append(entries, entry)
		err = c.Store.Put(logKey, entries[max(0, len(entries)-logSize):])
	}
	if err != nil {
		log.Printf("alarm log: %v", err)
	}
}

// Log returns the recent alarms, oldest first.
func (c Core) Log() ([]LogEntry, error) {
	entries := []LogEntry{}
	err := c.Store.Get(logKey, &entries)
	return entries, err
}
