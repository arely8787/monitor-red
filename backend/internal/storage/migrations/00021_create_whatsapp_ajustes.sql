-- +goose Up
-- Ajustes de WhatsApp (Tarea 9). Se leen de PostgreSQL en cada ciclo, no de la
-- memoria de la app, para que app1 y app2 respeten el mismo valor. Se editan
-- en Administración → Configuración (Tarea 14).
CREATE TABLE whatsapp_ajustes (
  id SMALLINT PRIMARY KEY CHECK (id = 1),
  -- Switch global "Notificaciones por WhatsApp activas".
  activo BOOLEAN NOT NULL DEFAULT TRUE,
  -- Anti-spam: no repetir la misma alerta del mismo equipo a la misma persona
  -- dentro de estos minutos. 0 lo desactiva. La recuperación siempre se envía.
  antispam_minutos INTEGER NOT NULL DEFAULT 15
    CONSTRAINT whatsapp_ajustes_antispam_check CHECK (antispam_minutos BETWEEN 0 AND 1440)
);
INSERT INTO whatsapp_ajustes (id) VALUES (1);

-- +goose Down
DROP TABLE whatsapp_ajustes;
