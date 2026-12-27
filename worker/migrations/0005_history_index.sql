-- Devices ask for the versions added since they last looked.
CREATE INDEX IF NOT EXISTS entry_history_by_user ON entry_history (user_id, id);
