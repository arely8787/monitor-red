-- +goose Up
-- Teléfono de WhatsApp en formato E.164 (por ejemplo +527711234567). Los
-- usuarios existentes quedan sin teléfono y con WhatsApp desactivado.
ALTER TABLE users
  ADD COLUMN telefono_whatsapp VARCHAR(20)
    CONSTRAINT users_telefono_whatsapp_e164 CHECK (telefono_whatsapp ~ '^\+[1-9][0-9]{7,14}$'),
  ADD COLUMN whatsapp_activo BOOLEAN NOT NULL DEFAULT false,
  ADD CONSTRAINT users_whatsapp_activo_requiere_telefono
    CHECK (NOT whatsapp_activo OR telefono_whatsapp IS NOT NULL);

-- +goose Down
ALTER TABLE users
  DROP CONSTRAINT users_whatsapp_activo_requiere_telefono,
  DROP COLUMN whatsapp_activo,
  DROP COLUMN telefono_whatsapp;
