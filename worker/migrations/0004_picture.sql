-- The address of the profile picture, as of the last sign-in.
ALTER TABLE users ADD COLUMN picture TEXT NOT NULL DEFAULT '';
