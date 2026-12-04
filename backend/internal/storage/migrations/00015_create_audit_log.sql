-- +goose Up
CREATE TABLE audit_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    user_name TEXT NOT NULL,
    accion TEXT NOT NULL,
    recurso TEXT NOT NULL CHECK (recurso IN ('usuario','dispositivo','alerta','ticket','enlace')),
    recurso_id BIGINT NOT NULL,
    detalle JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_user_id_idx ON audit_log (user_id, id DESC);
CREATE INDEX audit_log_resource_idx ON audit_log (recurso, id DESC);
CREATE INDEX audit_log_resource_id_idx ON audit_log (recurso, recurso_id, id DESC);

-- +goose Down
DROP TABLE audit_log;
