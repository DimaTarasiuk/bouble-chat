-- +goose Up
CREATE TABLE user_platform_days (
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  day DATE NOT NULL,
  platform TEXT NOT NULL,
  PRIMARY KEY (user_id, day, platform)
);

CREATE INDEX user_platform_days_day_idx ON user_platform_days (day);

-- +goose Down
DROP INDEX IF EXISTS user_platform_days_day_idx;
DROP TABLE IF EXISTS user_platform_days;
