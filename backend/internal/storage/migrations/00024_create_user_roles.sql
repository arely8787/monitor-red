-- +goose Up
CREATE TABLE user_roles (
  user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
  rol VARCHAR(16) CHECK (rol IN ('admin', 'operador', 'lector')),
  PRIMARY KEY (user_id, rol)
);

INSERT INTO user_roles (user_id, rol) SELECT id, rol FROM users;
ALTER TABLE users DROP COLUMN rol;

-- +goose Down
ALTER TABLE users ADD COLUMN rol VARCHAR(16) CHECK (rol IN ('admin', 'lector'));
-- El esquema anterior solo admite lector para quienes no tienen admin.
UPDATE users SET rol = CASE WHEN EXISTS (
  SELECT 1 FROM user_roles WHERE user_id = users.id AND rol = 'admin'
) THEN 'admin' ELSE 'lector' END;
ALTER TABLE users ALTER COLUMN rol SET NOT NULL;
DROP TABLE user_roles;
