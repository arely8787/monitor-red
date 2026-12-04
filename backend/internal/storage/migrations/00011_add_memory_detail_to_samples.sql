-- +goose Up
-- Detalle de memoria de RESTCONF: porcentaje, bytes del pool Processor y todos
-- los pools. NULL si no se midió. memory_percent conserva solo el porcentaje.
ALTER TABLE metric_samples ADD COLUMN memory_detail JSONB;

-- +goose Down
ALTER TABLE metric_samples DROP COLUMN memory_detail;
