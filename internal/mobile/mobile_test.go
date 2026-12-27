package mobile

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/shrsv/vigil/internal/store"
)

func core(t *testing.T) Core {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "vigil.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return Core{Store: db}
}

func at(hour, minute int) time.Time {
	return time.Date(2026, 3, 10, hour, minute, 0, 0, time.Local)
}

func handle(t *testing.T, c Core, now time.Time, event, payload string) Plan {
	t.Helper()
	plan, err := c.Handle(context.Background(), now, event, payload)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestAlarmAsksAndArmsTheNext(t *testing.T) {
	c := core(t)
	plan := handle(t, c, at(9, 15), Alarm, "0")
	if len(plan.Post) != 1 || plan.Post[0].Slot != at(9, 0).Unix() || !plan.Post[0].Actions {
		t.Fatalf("post = %+v", plan.Post)
	}
	if plan.NextAlarm != at(9, 30).UnixMilli() {
		t.Fatalf("next = %v", time.UnixMilli(plan.NextAlarm))
	}
	// The same slot is not asked about twice.
	if plan := handle(t, c, at(9, 16), Alarm, "0"); len(plan.Post) != 0 {
		t.Fatalf("asked again: %+v", plan.Post)
	}
	// An unanswered slot does not turn the next question into a summary.
	if plan := handle(t, c, at(9, 30), Alarm, "0"); len(plan.Post) != 1 || plan.Post[0].Slot != at(9, 15).Unix() {
		t.Fatalf("post = %+v", plan.Post)
	}
}

func TestFirstAlarmOnTimeAsksAboutItsSlot(t *testing.T) {
	// Installed mid-afternoon: the empty morning must not hide the question.
	c := core(t)
	due := strconv.FormatInt(at(14, 0).UnixMilli(), 10)
	plan := handle(t, c, at(14, 0).Add(time.Second), Alarm, due)
	if len(plan.Post) != 1 || plan.Post[0].Slot != at(13, 45).Unix() || !plan.Post[0].Actions {
		t.Fatalf("post = %+v", plan.Post)
	}
}

func TestLateAlarmSummarises(t *testing.T) {
	c := core(t)
	handle(t, c, at(9, 15), Alarm, "0")
	plan := handle(t, c, at(11, 2), Alarm, "0")
	if len(plan.Post) != 1 || plan.Post[0].Slot != 0 || plan.Post[0].Actions {
		t.Fatalf("post = %+v", plan.Post)
	}
	log, err := c.Log()
	if err != nil || len(log) != 2 || log[1].Result != "summary" {
		t.Fatalf("log = %+v, %v", log, err)
	}
}

func TestAnswerRecordsAndWithdraws(t *testing.T) {
	c := core(t)
	slot := at(9, 0)
	plan := handle(t, c, at(9, 16), Answer, `{"slot":`+itoa(slot.Unix())+`,"conscious":"kind_of"}`)
	if !slices.Contains(plan.Cancel, Tag(slot.Unix())) {
		t.Fatalf("cancel = %v", plan.Cancel)
	}
	entries, err := c.Store.Day(slot)
	if err != nil || len(entries) != 1 || entries[0].Conscious != "kind_of" || entries[0].DurationMin != 15 {
		t.Fatalf("entries = %+v, %v", entries, err)
	}
}

func TestTestNotificationRecordsNothing(t *testing.T) {
	c := core(t)
	handle(t, c, at(9, 16), Answer, `{"slot":-1,"conscious":"yes"}`)
	if entries, err := c.Store.Day(at(9, 0)); err != nil || len(entries) != 0 {
		t.Fatalf("entries = %+v, %v", entries, err)
	}
}

func TestNotificationsOffCancelsTheAlarm(t *testing.T) {
	c := core(t)
	set, err := c.Store.Settings()
	if err != nil {
		t.Fatal(err)
	}
	set.Notifications = false
	if err := c.Store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	if plan := handle(t, c, at(9, 15), Alarm, "0"); plan.NextAlarm != 0 || len(plan.Post) != 0 {
		t.Fatalf("plan = %+v", plan)
	}
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }
