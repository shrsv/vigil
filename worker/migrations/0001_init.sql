CREATE TABLE users (
  id         TEXT PRIMARY KEY,
  email      TEXT NOT NULL UNIQUE,
  name       TEXT NOT NULL DEFAULT '',
  rev        INTEGER NOT NULL DEFAULT 0, -- bumped by every sync that sends changes
  created_at INTEGER NOT NULL
);

-- One user can have several ways to sign in.
CREATE TABLE identities (
  provider TEXT NOT NULL,
  subject  TEXT NOT NULL,
  user_id  TEXT NOT NULL REFERENCES users(id),
  PRIMARY KEY (provider, subject)
);

CREATE TABLE login_requests (
  id         TEXT PRIMARY KEY,
  redirect   TEXT NOT NULL,
  app_state  TEXT NOT NULL,
  challenge  TEXT NOT NULL,
  expires_at INTEGER NOT NULL
);

CREATE TABLE login_codes (
  code_hash  TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES users(id),
  challenge  TEXT NOT NULL,
  expires_at INTEGER NOT NULL
);

CREATE TABLE sessions (
  token_hash TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES users(id),
  device     TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  last_seen  INTEGER NOT NULL
);

CREATE TABLE entries (
  user_id      TEXT    NOT NULL REFERENCES users(id),
  slot_start   INTEGER NOT NULL,
  duration_min INTEGER NOT NULL,
  text         TEXT    NOT NULL DEFAULT '',
  conscious    TEXT    NOT NULL DEFAULT '',
  updated_at   INTEGER NOT NULL,
  rev          INTEGER NOT NULL,
  PRIMARY KEY (user_id, slot_start)
);
CREATE INDEX entries_by_rev ON entries (user_id, rev, slot_start);

-- Versions that lost a conflict or were overwritten, so nothing typed is lost.
CREATE TABLE entry_history (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id      TEXT    NOT NULL,
  slot_start   INTEGER NOT NULL,
  duration_min INTEGER NOT NULL,
  text         TEXT    NOT NULL,
  conscious    TEXT    NOT NULL,
  updated_at   INTEGER NOT NULL,
  replaced_at  INTEGER NOT NULL
);
