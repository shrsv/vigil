package store

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

func TestPatchKeepsUnsetFields(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now()
	text, yes, bad := "wrote plan", "yes", "maybe"
	if err := s.Patch(now.Unix(), 15, &text, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Patch(now.Unix(), 15, nil, &yes); err != nil {
		t.Fatal(err)
	}
	if s.Patch(now.Unix(), 15, nil, &bad) == nil {
		t.Fatal("want error for invalid value")
	}
	got, err := s.Day(now)
	if err != nil || len(got) != 1 || got[0].Text != text || got[0].Conscious != yes {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestSettingsKeepPriceHistory(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "vigil.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	set := domain.DefaultSettings()
	set.DollarSlots = true
	if err := s.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	// A form that never loaded the history, and an older app's synced copy,
	// which knows nothing of it.
	set.SlotDollars = 70
	if err := s.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	for _, doc := range []string{`{"theme":"dark"}`, `{"priceHistory":[{"from":"2020-01-01","dollars":10}]}`} {
		if changed, err := s.ApplySettings(doc, 1); err != nil || !changed {
			t.Fatal(changed, err)
		}
	}
	got, err := s.Settings()
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format(time.DateOnly)
	want := []domain.PriceChange{{From: "2020-01-01", Dollars: 10}, {From: today, Dollars: 70}}
	if !got.DollarSlots || !reflect.DeepEqual(got.PriceHistory, want) {
		t.Fatalf("got %v", got.PriceHistory)
	}
}
