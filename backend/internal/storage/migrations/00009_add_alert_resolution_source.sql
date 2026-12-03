-- +goose Up
-- NULL para alertas abiertas y para las resueltas antes de registrar el origen.
ALTER TABLE alerts
  ADD COLUMN resolution_source TEXT
  CONSTRAINT alerts_resolution_source_check CHECK (resolution_source IN ('automatica', 'manual'));

-- +goose Down
ALTER TABLE alerts DROP COLUMN resolution_source;
