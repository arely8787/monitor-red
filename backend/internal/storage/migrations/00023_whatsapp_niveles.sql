-- +goose Up
-- Niveles que generan mensaje de WhatsApp (Tarea 14). El nivel bajo empieza
-- apagado. El aviso estable solo sale si se avisó la apertura de la alerta, por
-- eso siempre hace falta al menos un nivel de alerta: para no enviar nada está
-- el switch global (activo).
ALTER TABLE whatsapp_ajustes
  ADD COLUMN niveles TEXT[] NOT NULL DEFAULT '{medio,critico,estable}'
    CONSTRAINT whatsapp_ajustes_niveles_check CHECK (
      array_position(niveles, NULL) IS NULL
      AND niveles <@ ARRAY['bajo', 'medio', 'critico', 'estable']
      AND niveles && ARRAY['bajo', 'medio', 'critico']
    );

-- +goose Down
ALTER TABLE whatsapp_ajustes DROP COLUMN niveles;
