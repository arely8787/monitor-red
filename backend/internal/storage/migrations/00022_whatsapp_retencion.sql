-- +goose Up
-- Retención del historial de WhatsApp (Tarea 11). Guarda cuándo se hizo la
-- última limpieza, para que app1 y app2 (y los reinicios) la hagan una sola vez
-- al día.
ALTER TABLE whatsapp_ajustes ADD COLUMN ultima_limpieza TIMESTAMPTZ;

-- La limpieza se registra en la bitácora con el actor de sistema (user_id 0,
-- "Sistema"); user_id no tiene llave foránea, así que no hace falta cambiarlo.
ALTER TABLE audit_log
    DROP CONSTRAINT audit_log_recurso_check,
    ADD CONSTRAINT audit_log_recurso_check
        CHECK (recurso IN ('usuario','dispositivo','alerta','ticket','enlace','configuracion','notificacion_whatsapp'));

-- +goose Down
LOCK TABLE audit_log IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM audit_log WHERE recurso = 'notificacion_whatsapp') THEN
        RAISE EXCEPTION 'no se puede revertir 00022: existe auditoría de notificaciones de WhatsApp';
    END IF;
END
$$;
-- +goose StatementEnd
ALTER TABLE audit_log
    DROP CONSTRAINT audit_log_recurso_check,
    ADD CONSTRAINT audit_log_recurso_check
        CHECK (recurso IN ('usuario','dispositivo','alerta','ticket','enlace','configuracion'));
ALTER TABLE whatsapp_ajustes DROP COLUMN ultima_limpieza;
