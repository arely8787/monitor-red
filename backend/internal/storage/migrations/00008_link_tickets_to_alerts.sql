-- +goose Up
ALTER TABLE tickets
  ADD COLUMN alert_id BIGINT,
  ADD CONSTRAINT tickets_alert_id_fkey FOREIGN KEY (alert_id) REFERENCES alerts(id) ON DELETE SET NULL,
  ADD CONSTRAINT tickets_alert_id_key UNIQUE (alert_id);

-- +goose Down
ALTER TABLE tickets DROP COLUMN alert_id;
