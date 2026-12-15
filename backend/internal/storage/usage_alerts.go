package storage

import (
	"context"
	"fmt"
	"math"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/notifications"

	"github.com/jackc/pgx/v5"
)

// recordedSample es la muestra recién guardada que dispara la evaluación de
// las alertas de uso y de interfaces.
type recordedSample struct {
	deviceID  int64
	name      string
	updatedAt time.Time // configuración vigente del equipo
	sampleID  int64
	sampledAt time.Time
	values    map[string]*float64 // por métrica; nil si no se midió
}

// evaluateUsageAlerts abre y resuelve las alertas de CPU y memoria. Corre en
// la transacción de la muestra con la fila del equipo bloqueada, así dos
// réplicas no pueden abrir la misma alerta. Los umbrales se leen de
// PostgreSQL en cada muestra: app1 y app2 usan siempre el mismo valor.
func evaluateUsageAlerts(ctx context.Context, tx pgx.Tx, sample recordedSample) error {
	if sample.values[alerts.MetricCPU] == nil && sample.values[alerts.MetricMemory] == nil {
		return nil // una muestra sin mediciones no abre ni resuelve
	}
	var t monitoring.AlertThresholds
	if err := tx.QueryRow(ctx, "SELECT "+thresholdColumns+" FROM monitor_settings WHERE id=1").Scan(thresholdTargets(&t)...); err != nil {
		return err
	}
	h := alerts.UsageHysteresis{SamplesToOpen: t.SamplesToOpen, ResolveMargin: t.ResolveMarginPercent, SamplesToResolve: t.SamplesToResolve}

	rows, err := tx.Query(ctx, `SELECT tipo FROM alerts WHERE device_id=$1 AND estado='abierta' AND tipo=ANY($2)`,
		sample.deviceID, alerts.UsageTypes())
	if err != nil {
		return err
	}
	openTypes, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	isOpen := make(map[string]bool, len(openTypes))
	for _, kind := range openTypes {
		isOpen[kind] = true
	}

	recent := make(map[string][]float64)
	var toResolve []string
	for _, rule := range alerts.UsageRules(t.HighPercent, t.VeryHighPercent) {
		if sample.values[rule.Metric] == nil {
			continue // el hueco no cuenta: la alerta sigue como estaba
		}
		if _, ok := recent[rule.Metric]; !ok {
			if recent[rule.Metric], err = recentUsage(ctx, tx, sample, rule.Metric, max(h.SamplesToOpen, h.SamplesToResolve)); err != nil {
				return err
			}
		}
		values := recent[rule.Metric]
		switch {
		case isOpen[rule.Type] && alerts.ShouldResolve(values, rule.Threshold, h):
			toResolve = append(toResolve, rule.Type)
		case !isOpen[rule.Type] && alerts.ShouldOpen(values, rule.Threshold, h):
			if err := openUsageAlert(ctx, tx, sample, rule, values[0], h.SamplesToOpen); err != nil {
				return err
			}
		}
	}
	if len(toResolve) == 0 {
		return nil
	}
	rows, err = tx.Query(ctx, `UPDATE alerts
SET estado='resuelta', resolved_at=GREATEST(inicio,$3::timestamptz), resolution_source=$4
WHERE device_id=$1 AND tipo=ANY($2) AND estado='abierta' RETURNING id`,
		sample.deviceID, toResolve, sample.sampledAt, alerts.ResolvedAutomatically)
	if err != nil {
		return err
	}
	resolved, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	return alertsResolvedAutomatically(ctx, tx, resolved)
}

// recentUsage devuelve las últimas mediciones de la métrica, de la más
// reciente a la más vieja, saltando las muestras sin medición. Solo cuentan
// las muestras de la configuración vigente del equipo.
func recentUsage(ctx context.Context, tx pgx.Tx, sample recordedSample, metric string, limit int) ([]float64, error) {
	column := map[string]string{alerts.MetricCPU: "cpu_percent", alerts.MetricMemory: "memory_percent"}[metric]
	rows, err := tx.Query(ctx, `SELECT `+column+` FROM metric_samples
WHERE device_id=$1 AND `+column+` IS NOT NULL AND sampled_at >= $2 AND (sampled_at,id) <= ($3,$4)
ORDER BY sampled_at DESC,id DESC LIMIT $5`, sample.deviceID, sample.updatedAt, sample.sampledAt, sample.sampleID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[float64])
}

var usageLabels = map[string]string{
	alerts.CPUHigh:        "CPU alta",
	alerts.CPUVeryHigh:    "CPU muy alta",
	alerts.MemoryHigh:     "Memoria alta",
	alerts.MemoryVeryHigh: "Memoria muy alta",
}

var levelTitles = map[string]string{
	alerts.LevelLow:      "Alerta de nivel bajo",
	alerts.LevelMedium:   "Alerta de nivel medio",
	alerts.LevelCritical: "Alerta crítica",
}

// openUsageAlert crea la alerta, su ticket si el nivel lo pide (prioridad
// Media) y el aviso a cada usuario activo.
func openUsageAlert(ctx context.Context, tx pgx.Tx, sample recordedSample, rule alerts.UsageRule, current float64, samples int) error {
	metric := map[string]string{alerts.MetricCPU: "La CPU", alerts.MetricMemory: "La memoria"}[rule.Metric]
	message := fmt.Sprintf("%s está al %d %% (umbral %d %%, %s).", metric, int(math.Round(current)), rule.Threshold, samplesText(samples))
	var alertID int64
	err := tx.QueryRow(ctx, `
WITH opened AS (
  INSERT INTO alerts(device_id,dispositivo,tipo,severidad,inicio)
  VALUES ($1,$2,$3,$4,$5)
  RETURNING id,dispositivo
), ticket AS (
  INSERT INTO tickets(titulo,descripcion,prioridad,alert_id)
  SELECT $6::text || ' · ' || left(dispositivo,155), 'Ticket automático de la alerta #' || id || '. ' || $7::text, 'Media', id
  FROM opened WHERE $8::boolean
  ON CONFLICT (alert_id) DO NOTHING
  RETURNING id,alert_id
), notified AS (
INSERT INTO notifications(user_id,tipo,titulo,mensaje,alert_id,ticket_id)
SELECT u.id,$9,$10::text || ': ' || o.dispositivo,
  $7::text || COALESCE(' Se abrió el ticket #' || t.id || '.', ''),
  o.id,t.id
FROM opened o LEFT JOIN ticket t ON t.alert_id=o.id CROSS JOIN users u
WHERE u.active
ORDER BY u.id
)
SELECT id FROM opened`, sample.deviceID, sample.name, rule.Type, rule.Level, sample.sampledAt,
		usageLabels[rule.Type], message, rule.Ticket(), notifications.AlertOpened, levelTitles[rule.Level]).Scan(&alertID)
	if err != nil {
		return err
	}
	return enqueueWhatsApp(ctx, tx, []whatsAppEvent{whatsAppEvent{alertID: alertID, level: rule.Level, description: message}})
}

func samplesText(n int) string {
	if n == 1 {
		return "1 muestra"
	}
	return fmt.Sprintf("%d muestras seguidas", n)
}
