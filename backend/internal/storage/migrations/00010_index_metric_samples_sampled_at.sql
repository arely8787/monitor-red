-- +goose Up
-- El tablero agrega muestras de todos los equipos por rango de fechas.
CREATE INDEX metric_samples_sampled_at_idx ON metric_samples (sampled_at);

-- +goose Down
DROP INDEX metric_samples_sampled_at_idx;
