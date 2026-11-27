-- +goose Up
CREATE TABLE users (
  id BIGSERIAL PRIMARY KEY,
  email VARCHAR(255) NOT NULL UNIQUE,
  nombre VARCHAR(255) NOT NULL,
  password_hash TEXT NOT NULL,
  rol VARCHAR(16) NOT NULL CHECK (rol IN ('admin', 'lector')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE users;
