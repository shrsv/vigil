package main

import (
	"log"
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

const (
	slotCategory = "slot"
	testSlot     = "test"
	writeAction  = "write"
)

// values fills the notification variables from today's entries.
func (v *Vigil) values(set domain.Settings, slot domain.Slot) map[string]string {
	now := time.Now()
	entries, err := v.store.Recent(now)
	if err != nil {
		log.Printf("notification wording: %v", err)
	}
	return domain.Values(now, set, entries, slot)
}
