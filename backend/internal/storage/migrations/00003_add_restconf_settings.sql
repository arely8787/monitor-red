-- +goose Up
ALTER TABLE devices
  ADD COLUMN restconf_port INTEGER NOT NULL DEFAULT 443,
  ADD COLUMN restconf_usuario TEXT NOT NULL DEFAULT '',
  ADD COLUMN restconf_password_ciphertext BYTEA,
  ADD COLUMN restconf_insecure_tls BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE devices
  DROP COLUMN restconf_insecure_tls,
  DROP COLUMN restconf_password_ciphertext,
  DROP COLUMN restconf_usuario,
  DROP COLUMN restconf_port;
