-- +goose Up
-- Niveles de alerta del plan de WhatsApp: bajo, medio y critico (sin acento).
-- "estable" no es una severidad: es el aviso de que una alerta se resolvió.
ALTER TABLE alerts DROP CONSTRAINT alerts_severidad_check;
UPDATE alerts SET severidad = CASE severidad
  WHEN 'critica' THEN 'critico'
  WHEN 'advertencia' THEN 'medio'
  WHEN 'info' THEN 'bajo'
END;
ALTER TABLE alerts ADD CONSTRAINT alerts_severidad_check
  CHECK (severidad IN ('bajo', 'medio', 'critico'));

-- Umbrales de CPU y memoria (un solo juego para ambas) y la histéresis de
-- resolución: una alerta se resuelve cuando el valor queda al menos
-- margen_resolucion_pct por debajo de su umbral durante muestras_resolucion
-- muestras seguidas.
ALTER TABLE monitor_settings
  ADD COLUMN umbral_alto_pct INTEGER NOT NULL DEFAULT 80,
  ADD COLUMN umbral_muy_alto_pct INTEGER NOT NULL DEFAULT 95,
  ADD COLUMN muestras_umbral INTEGER NOT NULL DEFAULT 3,
  ADD COLUMN margen_resolucion_pct INTEGER NOT NULL DEFAULT 5,
  ADD COLUMN muestras_resolucion INTEGER NOT NULL DEFAULT 2,
  ADD CONSTRAINT monitor_settings_umbrales_check CHECK (
    umbral_alto_pct BETWEEN 1 AND 99
    AND umbral_muy_alto_pct BETWEEN 2 AND 100
    AND umbral_alto_pct < umbral_muy_alto_pct
    AND muestras_umbral BETWEEN 1 AND 100
    AND margen_resolucion_pct BETWEEN 1 AND 99
    AND margen_resolucion_pct < umbral_alto_pct
    AND muestras_resolucion BETWEEN 1 AND 100
  );

-- +goose Down
ALTER TABLE monitor_settings
  DROP CONSTRAINT monitor_settings_umbrales_check,
  DROP COLUMN muestras_resolucion,
  DROP COLUMN margen_resolucion_pct,
  DROP COLUMN muestras_umbral,
  DROP COLUMN umbral_muy_alto_pct,
  DROP COLUMN umbral_alto_pct;

ALTER TABLE alerts DROP CONSTRAINT alerts_severidad_check;
UPDATE alerts SET severidad = CASE severidad
  WHEN 'critico' THEN 'critica'
  WHEN 'medio' THEN 'advertencia'
  WHEN 'bajo' THEN 'info'
END;
ALTER TABLE alerts ADD CONSTRAINT alerts_severidad_check
  CHECK (severidad IN ('critica', 'advertencia', 'info'));
