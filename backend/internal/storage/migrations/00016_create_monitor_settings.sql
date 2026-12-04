-- +goose Up
CREATE TABLE monitor_settings (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    interval_ns BIGINT CHECK (interval_ns BETWEEN 1000000000 AND 86400000000000),
    failure_threshold INTEGER CHECK (failure_threshold BETWEEN 2 AND 100)
);
INSERT INTO monitor_settings (id) VALUES (1);

ALTER TABLE audit_log
    DROP CONSTRAINT audit_log_recurso_check,
    ADD CONSTRAINT audit_log_recurso_check
        CHECK (recurso IN ('usuario','dispositivo','alerta','ticket','enlace','configuracion'));

-- +goose Down
LOCK TABLE audit_log IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM audit_log WHERE recurso = 'configuracion') THEN
        RAISE EXCEPTION 'no se puede revertir 00016: existe auditoría de configuración';
    END IF;
END
$$;
-- +goose StatementEnd
ALTER TABLE audit_log
    DROP CONSTRAINT audit_log_recurso_check,
    ADD CONSTRAINT audit_log_recurso_check
        CHECK (recurso IN ('usuario','dispositivo','alerta','ticket','enlace'));
DROP TABLE monitor_settings;
