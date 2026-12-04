-- +goose Up
-- Enlaces capturados por un admin. Cada extremo es un dispositivo con interfaz
-- o un nombre externo (equipo fuera del inventario).
CREATE TABLE links (
  id BIGSERIAL PRIMARY KEY,
  device_a_id BIGINT REFERENCES devices(id) ON DELETE CASCADE,
  interface_a TEXT,
  external_a TEXT,
  device_b_id BIGINT REFERENCES devices(id) ON DELETE CASCADE,
  interface_b TEXT,
  external_b TEXT,
  descripcion TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT links_endpoint_a_check CHECK (
    (device_a_id IS NOT NULL AND interface_a IS NOT NULL AND external_a IS NULL)
    OR (device_a_id IS NULL AND interface_a IS NULL AND external_a IS NOT NULL)),
  CONSTRAINT links_endpoint_b_check CHECK (
    (device_b_id IS NOT NULL AND interface_b IS NOT NULL AND external_b IS NULL)
    OR (device_b_id IS NULL AND interface_b IS NULL AND external_b IS NOT NULL)),
  CONSTRAINT links_one_device_check CHECK (device_a_id IS NOT NULL OR device_b_id IS NOT NULL),
  CONSTRAINT links_distinct_endpoints_check CHECK (
    device_a_id IS DISTINCT FROM device_b_id OR interface_a IS DISTINCT FROM interface_b),
  CONSTRAINT links_text_length_check CHECK (
    char_length(coalesce(interface_a, external_a)) BETWEEN 1 AND 64
    AND char_length(coalesce(interface_b, external_b)) BETWEEN 1 AND 64
    AND char_length(descripcion) <= 255)
);

-- Una interfaz de un dispositivo está como máximo en un enlace. Estos índices
-- lo garantizan por columna; el cruce A/B lo valida el alta con bloqueo.
CREATE UNIQUE INDEX links_endpoint_a_key ON links (device_a_id, interface_a) WHERE device_a_id IS NOT NULL;
CREATE UNIQUE INDEX links_endpoint_b_key ON links (device_b_id, interface_b) WHERE device_b_id IS NOT NULL;

-- +goose Down
DROP TABLE links;
