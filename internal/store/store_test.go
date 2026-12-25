package store

import (
	"path/filepath"
	"testing"
	"time"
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
