-- +goose Up
ALTER TABLE users
  ADD COLUMN active BOOLEAN NOT NULL DEFAULT TRUE,
  ADD COLUMN session_version BIGINT NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE users
  DROP COLUMN session_version,
  DROP COLUMN active;
