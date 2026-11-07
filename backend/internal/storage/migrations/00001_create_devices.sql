-- +goose Up
CREATE TABLE devices (
  id BIGSERIAL PRIMARY KEY,
  nombre VARCHAR(255) NOT NULL,
  ip VARCHAR(253) NOT NULL,
  tipo VARCHAR(20) NOT NULL CHECK (tipo IN ('router', 'switch', 'servidor')),
  ubicacion TEXT NOT NULL DEFAULT '',
  fabricante VARCHAR(255) NOT NULL DEFAULT '',
  modelo VARCHAR(255) NOT NULL DEFAULT '',
  metodo VARCHAR(20) NOT NULL CHECK (metodo IN ('snmp', 'restconf', 'ping')),
  descripcion TEXT NOT NULL DEFAULT '',
  estado VARCHAR(20) NOT NULL DEFAULT 'desconocido' CHECK (estado IN ('desconocido', 'online', 'warning', 'offline')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX devices_ip_unique_idx ON devices (LOWER(ip));

-- +goose Down
DROP TABLE devices;
