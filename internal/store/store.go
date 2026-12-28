// Package store is the local SQLite database. All writes land here first;
// rows marked dirty are what a later sync will push.
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	_ "modernc.org/sqlite"

	"github.com/shrsv/vigil/internal/domain"
)

type Store struct{ db *sql.DB }

// Open opens (creating if needed) the database at path.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS entries (
			slot_start   INTEGER PRIMARY KEY,
			duration_min INTEGER NOT NULL,
			text         TEXT    NOT NULL DEFAULT '',
			conscious    TEXT    NOT NULL DEFAULT '',
			updated_at   INTEGER NOT NULL,
			dirty        INTEGER NOT NULL DEFAULT 1
		);
		CREATE TABLE IF NOT EXISTS history (
			slot_start  INTEGER NOT NULL,
			text        TEXT    NOT NULL,
			conscious   TEXT    NOT NULL,
			updated_at  INTEGER NOT NULL,
			replaced_at INTEGER NOT NULL,
			PRIMARY KEY (slot_start, updated_at, text, conscious)
		);
		CREATE TABLE IF NOT EXISTS kv (key TEXT PRIMARY KEY, value TEXT NOT NULL);
	`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("creating schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Patch records a slot. A nil field keeps its stored value, so answering
// Yes/No from a notification never wipes text typed earlier.
func (s *Store) Patch(slotStart int64, durationMin int, text, conscious *string) error {
	if conscious != nil && !domain.ValidConscious(*conscious) {
		return fmt.Errorf("invalid conscious value %q", *conscious)
	}
	_, err := s.db.Exec(`
		INSERT INTO entries (slot_start, duration_min, text, conscious, updated_at, dirty)
		VALUES (?1, ?2, COALESCE(?3, ''), COALESCE(?4, ''), ?5, 1)
		ON CONFLICT (slot_start) DO UPDATE SET
			text       = COALESCE(?3, text),
			conscious  = COALESCE(?4, conscious),
			updated_at = ?5,
			dirty      = 1`,
		slotStart, durationMin, text, conscious, time.Now().UnixMilli())
	return err
}

// PatchSlot records the slot that starts at start. An existing longer entry may
// cover it, and then that one is edited.
func (s *Store) PatchSlot(start int64, text, conscious *string) error {
	set, err := s.Settings()
	if err != nil {
		return err
	}
	entries, err := s.Day(time.Unix(start, 0))
	if err != nil {
		return err
	}
	duration := set.SlotMinutes
	if e, ok := domain.Covering(entries, time.Unix(start, 0)); ok {
		start, duration = e.SlotStart, e.DurationMin
	}
	return s.Patch(start, duration, text, conscious)
}

// Range returns entries with from <= slot_start < to.
func (s *Store) Range(from, to time.Time) ([]domain.Entry, error) {
	rows, err := s.db.Query(`
		SELECT slot_start, duration_min, text, conscious, updated_at
		FROM entries WHERE slot_start >= ? AND slot_start < ? ORDER BY slot_start`,
		from.Unix(), to.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Entry
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(&e.SlotStart, &e.DurationMin, &e.Text, &e.Conscious, &e.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Day returns the entries of the local day containing t.
func (s *Store) Day(t time.Time) ([]domain.Entry, error) {
	y, m, d := t.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	return s.Range(start, start.AddDate(0, 0, 1))
}

// Recent returns the entries of t's local day and the day before, which is
// still being asked about just after midnight.
func (s *Store) Recent(t time.Time) ([]domain.Entry, error) {
	y, m, d := t.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	return s.Range(start.AddDate(0, 0, -1), start.AddDate(0, 0, 1))
}

func (s *Store) Settings() (domain.Settings, error) {
	out := domain.DefaultSettings()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM kv WHERE key = 'settings'`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	err = json.Unmarshal([]byte(raw), &out)
	out.Upgrade()
	return out, err
}

// SaveSettings stores a change made by the user.
func (s *Store) SaveSettings(v domain.Settings) error {
	if err := v.Validate(); err != nil {
		return err
	}
	// The history is kept here; what the form sends back may be out of date.
	previous, err := s.Settings()
	if err != nil {
		return err
	}
	v.PriceHistory = previous.PriceHistory
	v.RecordPrice(time.Now())
	stamp, err := s.nextStamp()
	if err != nil {
		return err
	}
	return s.writeSettings(v, stamp)
}

// writeSettings stores the settings and their stamp together.
func (s *Store) writeSettings(v domain.Settings, stamp int64) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO kv (key, value) VALUES ('settings', ?), (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, string(raw), settingsStampKey, strconv.FormatInt(stamp, 10))
	return err
}

// Days returns the local dates in [from, to) that have something recorded.
func (s *Store) Days(from, to time.Time) ([]string, error) {
	entries, err := s.Range(from, to)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, e := range entries {
		day := time.Unix(e.SlotStart, 0).In(from.Location()).Format(time.DateOnly)
		if e.Filled() && (len(out) == 0 || out[len(out)-1] != day) {
			out = append(out, day)
		}
	}
	return out, nil
}
