-- +goose Up
ALTER TABLE users
  ADD COLUMN search_exact_login BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS search_exact_login;
