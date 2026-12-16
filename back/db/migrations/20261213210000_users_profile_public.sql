-- +goose Up
ALTER TABLE users ADD COLUMN profile_public BOOLEAN NOT NULL DEFAULT TRUE;
UPDATE users SET profile_public = NOT search_exact_login;
ALTER TABLE users DROP COLUMN search_exact_login;

-- +goose Down
ALTER TABLE users ADD COLUMN search_exact_login BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE users SET search_exact_login = NOT profile_public;
ALTER TABLE users DROP COLUMN IF EXISTS profile_public;
