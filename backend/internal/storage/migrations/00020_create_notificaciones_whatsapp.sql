-- +goose Up
-- Historial de notificaciones de WhatsApp (Tarea 8). Una fila por mensaje y
-- destinatario; se conserva WHATSAPP_RETENCION_DIAS días (Tarea 11).
CREATE TABLE notificaciones_whatsapp (
  id BIGSERIAL PRIMARY KEY,
  -- NULL en el mensaje de prueba (Tarea 12) o si la alerta se eliminó.
  alerta_id BIGINT REFERENCES alerts(id) ON DELETE SET NULL,
  -- NULL si el usuario se eliminó: el registro de lo enviado se conserva.
  usuario_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
  -- Número al que se envió, en E.164; puede diferir del actual del usuario.
  telefono VARCHAR(20) NOT NULL
    CONSTRAINT notificaciones_whatsapp_telefono_e164 CHECK (telefono ~ '^\+[1-9][0-9]{7,14}$'),

  nivel TEXT NOT NULL
    CONSTRAINT notificaciones_whatsapp_nivel_check CHECK (nivel IN ('bajo', 'medio', 'critico', 'estable')),
  descripcion TEXT NOT NULL,
  recomendacion TEXT NOT NULL,
  -- Texto completo tal cual se envió; no se edita.
  mensaje TEXT NOT NULL,
  -- Variables de la plantilla de Meta, en orden (nivel, dispositivo,
  -- descripción, hora, recomendación), para enviar y reintentar sin rearmar.
  parametros JSONB NOT NULL DEFAULT '[]'::jsonb
    CONSTRAINT notificaciones_whatsapp_parametros_array CHECK (jsonb_typeof(parametros) = 'array'),

  estado_envio TEXT NOT NULL DEFAULT 'pendiente'
    CONSTRAINT notificaciones_whatsapp_estado_envio_check CHECK (estado_envio IN ('pendiente', 'enviado', 'fallido')),
  intentos INTEGER NOT NULL DEFAULT 0
    CONSTRAINT notificaciones_whatsapp_intentos_check CHECK (intentos BETWEEN 0 AND 100),
  -- Cuándo puede tomarla el worker de envío (reintentos con espera creciente).
  siguiente_intento TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  ultimo_error TEXT,
  -- ID que regresa Meta (wamid...).
  id_externo TEXT,

  estado_atencion TEXT NOT NULL DEFAULT 'sin_revisar'
    CONSTRAINT notificaciones_whatsapp_estado_atencion_check CHECK (estado_atencion IN ('sin_revisar', 'en_revision', 'atendida')),
  nota TEXT NOT NULL DEFAULT ''
    CONSTRAINT notificaciones_whatsapp_nota_check CHECK (char_length(nota) <= 2000),

  creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  enviado_en TIMESTAMPTZ,
  actualizado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  -- Un mensaje enviado tiene fecha de envío; uno sin enviar no.
  CONSTRAINT notificaciones_whatsapp_enviado_en_check CHECK ((estado_envio = 'enviado') = (enviado_en IS NOT NULL))
);

-- Filtros y orden del historial (Tareas 12 y 13) y limpieza por fecha (Tarea 11).
CREATE INDEX notificaciones_whatsapp_creado_en_idx ON notificaciones_whatsapp (creado_en DESC, id DESC);
CREATE INDEX notificaciones_whatsapp_usuario_idx ON notificaciones_whatsapp (usuario_id, creado_en DESC);
CREATE INDEX notificaciones_whatsapp_nivel_idx ON notificaciones_whatsapp (nivel, creado_en DESC);
-- Cola del worker de envío (Tarea 9): estado y momento del siguiente intento.
CREATE INDEX notificaciones_whatsapp_estado_envio_idx ON notificaciones_whatsapp (estado_envio, siguiente_intento);
-- Un aviso por alerta, destinatario y nivel: la apertura y la resolución
-- (estable) de una alerta no se encolan dos veces aunque corran dos réplicas.
CREATE UNIQUE INDEX notificaciones_whatsapp_aviso_key ON notificaciones_whatsapp (alerta_id, usuario_id, nivel)
  WHERE alerta_id IS NOT NULL AND usuario_id IS NOT NULL;

-- +goose Down
DROP TABLE notificaciones_whatsapp;
