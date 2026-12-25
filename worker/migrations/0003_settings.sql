-- One settings document per user; the newest change wins.
CREATE TABLE settings (
  user_id    TEXT PRIMARY KEY REFERENCES users(id),
  data       TEXT    NOT NULL,
  updated_at INTEGER NOT NULL
);
