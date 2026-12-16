-- +goose Up
ALTER TABLE users ADD COLUMN display_name VARCHAR(40) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS display_name;
