-- +goose Up
-- Interfaz de la alerta interfaz_caida (Tarea 5c). NULL en los demás tipos.
ALTER TABLE alerts
  ADD COLUMN interfaz TEXT,
  ADD CONSTRAINT alerts_interfaz_check CHECK ((tipo = 'interfaz_caida') = (interfaz IS NOT NULL));

-- Como máximo una alerta abierta por equipo e interfaz. El candado del equipo
-- ya lo garantiza; el índice es la red de seguridad.
CREATE UNIQUE INDEX alerts_interfaz_abierta_key
  ON alerts (device_id, interfaz)
  WHERE tipo = 'interfaz_caida' AND estado = 'abierta';

-- +goose Down
-- Las alertas interfaz_caida se conservan; solo se pierde el nombre de la
-- interfaz, que también queda en el texto del ticket y de los avisos.
DROP INDEX alerts_interfaz_abierta_key;
ALTER TABLE alerts DROP COLUMN interfaz;
