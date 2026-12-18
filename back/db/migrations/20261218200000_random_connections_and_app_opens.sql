-- +goose Up
CREATE TABLE random.connections (
  guest_id UUID PRIMARY KEY REFERENCES random.guests(id) ON DELETE CASCADE,
  last_seen TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX random_connections_last_seen_idx ON random.connections (last_seen);

CREATE TABLE user_app_opens (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  platform TEXT NOT NULL DEFAULT '',
  opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX user_app_opens_opened_at_idx ON user_app_opens (opened_at);
CREATE INDEX user_app_opens_user_id_idx ON user_app_opens (user_id);

-- +goose Down
DROP INDEX IF EXISTS user_app_opens_user_id_idx;
DROP INDEX IF EXISTS user_app_opens_opened_at_idx;
DROP TABLE IF EXISTS user_app_opens;
DROP INDEX IF EXISTS random_connections_last_seen_idx;
DROP TABLE IF EXISTS random.connections;
