-- +goose Up
CREATE TABLE metric_samples (
  id BIGSERIAL PRIMARY KEY,
  device_id BIGINT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  cpu_percent DOUBLE PRECISION,
  memory_percent DOUBLE PRECISION,
  interfaces JSONB NOT NULL DEFAULT '{}'::JSONB,
  available BOOLEAN NOT NULL,
  sampled_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX metric_samples_device_sampled_at_idx
  ON metric_samples (device_id, sampled_at DESC);

CREATE TABLE alerts (
  id BIGSERIAL PRIMARY KEY,
  device_id BIGINT REFERENCES devices(id) ON DELETE SET NULL,
  dispositivo TEXT NOT NULL,
  tipo TEXT NOT NULL,
  severidad TEXT NOT NULL CHECK (severidad IN ('critica', 'advertencia', 'info')),
  estado TEXT NOT NULL DEFAULT 'abierta' CHECK (estado IN ('abierta', 'resuelta')),
  inicio TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  resolved_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE alerts;
DROP TABLE metric_samples;
