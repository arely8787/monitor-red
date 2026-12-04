-- +goose Up
-- Reportes de incidentes: filtra por tipo y rango de inicio, en el orden del reporte.
CREATE INDEX alerts_tipo_inicio_idx ON alerts (tipo, inicio DESC, id DESC);

-- +goose Down
DROP INDEX alerts_tipo_inicio_idx;
