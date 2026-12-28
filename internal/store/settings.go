package store

import (
	"encoding/json"
	"reflect"
	"time"
)

// settingsStampKey records when the settings last changed, for sync.
const settingsStampKey = "settingsStamp"

// SettingsDoc returns the saved settings and when they changed (unix
// milliseconds). A stamp of 0 means they were never saved. Settings saved
// before stamps existed get 1, so any stamped change beats them.
func (s *Store) SettingsDoc() (data string, stamp int64, err error) {
	var saved []json.RawMessage
	rows, err := s.db.Query(`SELECT value FROM kv WHERE key = 'settings'`)
	if err != nil {
		return "", 0, err
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return "", 0, err
		}
		saved = append(saved, json.RawMessage(raw))
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(saved) == 0 {
		return "", 0, err
	}
	stamp = 1
	if err := s.Get(settingsStampKey, &stamp); err != nil {
		return "", 0, err
	}
	return string(saved[0]), stamp, nil
}

// ApplySettings replaces the settings with a synced copy and reports whether
// anything visible changed. Fields the copy lacks keep their local values; a
// copy this version cannot accept is ignored.
func (s *Store) ApplySettings(data string, stamp int64) (bool, error) {
	before, err := s.Settings()
	if err != nil {
		return false, err
	}
	after := before
	after.PriceHistory = nil // or decoding would write into before's
	if json.Unmarshal([]byte(data), &after) != nil {
		return false, nil
	}
	after.Upgrade()
	after.MergePrices(before.PriceHistory)
	after.RecordPrice(time.Now())
	if after.Validate() != nil {
		return false, nil
	}
	if err := s.writeSettings(after, stamp); err != nil {
		return false, err
	}
	return !reflect.DeepEqual(after, before), nil
}

// nextStamp is later than the previous one even if the clock went backwards.
func (s *Store) nextStamp() (int64, error) {
	_, previous, err := s.SettingsDoc()
	return max(time.Now().UnixMilli(), previous+1), err
}
