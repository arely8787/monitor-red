-- +goose Up
-- tipo queda NULL solo en filas anteriores a esta migración.
ALTER TABLE notifications
  ADD COLUMN tipo TEXT
    CONSTRAINT notifications_tipo_check CHECK (tipo IN ('alerta_abierta', 'alerta_resuelta', 'ticket_asignado')),
  ADD COLUMN alert_id BIGINT REFERENCES alerts(id) ON DELETE SET NULL,
  ADD COLUMN ticket_id BIGINT REFERENCES tickets(id) ON DELETE SET NULL;

CREATE INDEX notifications_user_id_idx ON notifications (user_id, id DESC);

-- +goose Down
DROP INDEX notifications_user_id_idx;
ALTER TABLE notifications
  DROP COLUMN ticket_id,
  DROP COLUMN alert_id,
  DROP COLUMN tipo;
