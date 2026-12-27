package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

// Dirty returns up to limit entries not yet sent to the server.
func (s *Store) Dirty(limit int) ([]domain.Entry, error) {
	rows, err := s.db.Query(`SELECT slot_start, duration_min, text, conscious, updated_at
		FROM entries WHERE dirty = 1 ORDER BY slot_start LIMIT ?`, limit)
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

// Synced records one successful exchange: sent is what the server accepted,
// received is its versions of those and of anything changed elsewhere. It
// reports whether any local entry changed. An edit made while the request was
// in flight stays dirty and is kept unless the server's is newer.
func (s *Store) Synced(sent, received []domain.Entry) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	for _, e := range sent {
		if _, err := tx.Exec(`UPDATE entries SET dirty = 0 WHERE slot_start = ? AND updated_at = ?`,
			e.SlotStart, e.UpdatedAt); err != nil {
			return false, err
		}
	}
	changed := false
	for _, e := range received {
		res, err := tx.Exec(`
			INSERT INTO entries (slot_start, duration_min, text, conscious, updated_at, dirty)
			VALUES (?1, ?2, ?3, ?4, ?5, 0)
			ON CONFLICT (slot_start) DO UPDATE SET
				duration_min = ?2, text = ?3, conscious = ?4, updated_at = ?5, dirty = 0
			WHERE (dirty = 0 OR ?5 > updated_at)
				AND (duration_min <> ?2 OR text <> ?3 OR conscious <> ?4 OR updated_at <> ?5)`,
			e.SlotStart, e.DurationMin, e.Text, e.Conscious, e.UpdatedAt)
		if err != nil {
			return false, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			changed = true
		}
	}
	return changed, tx.Commit()
}

// AddHistory keeps the replaced versions the server reports, and says whether
// any was new.
func (s *Store) AddHistory(versions []domain.Version) (bool, error) {
	added := false
	for _, v := range versions {
		res, err := s.db.Exec(`INSERT OR IGNORE INTO history (slot_start, text, conscious, updated_at, replaced_at)
			VALUES (?, ?, ?, ?, ?)`, v.SlotStart, v.Text, v.Conscious, v.UpdatedAt, v.ReplacedAt)
		if err != nil {
			return added, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			added = true
		}
	}
	return added, nil
}

// History returns the replaced versions with from <= slot_start < to, by slot.
func (s *Store) History(from, to time.Time) (map[int64][]domain.Version, error) {
	rows, err := s.db.Query(`SELECT slot_start, text, conscious, updated_at, replaced_at
		FROM history WHERE slot_start >= ? AND slot_start < ?`, from.Unix(), to.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]domain.Version{}
	for rows.Next() {
		var v domain.Version
		if err := rows.Scan(&v.SlotStart, &v.Text, &v.Conscious, &v.UpdatedAt, &v.ReplacedAt); err != nil {
			return nil, err
		}
		out[v.SlotStart] = append(out[v.SlotStart], v)
	}
	return out, rows.Err()
}

// Waiting counts the entries not yet sent.
func (s *Store) Waiting() (n int, err error) {
	err = s.db.QueryRow(`SELECT COUNT(*) FROM entries WHERE dirty = 1`).Scan(&n)
	return n, err
}

// ResendAll marks every entry to be sent again, for a new sign-in.
func (s *Store) ResendAll() error {
	_, err := s.db.Exec(`UPDATE entries SET dirty = 1`)
	return err
}

// DeleteEntries removes every entry, and rewrites the database so the text does
// not linger in free pages.
func (s *Store) DeleteEntries() error {
	for _, q := range []string{`DELETE FROM entries`, `DELETE FROM history`, `VACUUM`, `PRAGMA wal_checkpoint(TRUNCATE)`} {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

// ForgetPending stops unsent entries from being uploaded until edited again.
func (s *Store) ForgetPending() error {
	_, err := s.db.Exec(`UPDATE entries SET dirty = 0`)
	return err
}

// Get loads a JSON value saved with Put. A missing key leaves out unchanged.
func (s *Store) Get(key string, out any) error {
	var raw string
	err := s.db.QueryRow(`SELECT value FROM kv WHERE key = ?`, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(raw), out)
}

func (s *Store) Put(key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO kv (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, string(raw))
	return err
}
