-- Who may sign in, besides the admin. Managed by the admin from the app.
CREATE TABLE invites (
  email      TEXT PRIMARY KEY, -- lower case
  invited_at INTEGER NOT NULL
);
