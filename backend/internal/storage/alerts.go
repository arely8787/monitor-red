package storage

import (
	"context"
	"errors"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/notifications"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AlertStore struct{ pool *pgxpool.Pool }

func NewAlertStore(pool *pgxpool.Pool) *AlertStore { return &AlertStore{pool: pool} }

// tickets.alert_id es único: la subconsulta devuelve como máximo un ticket.
// Se usa una subconsulta y no un JOIN para poder reutilizarla en UPDATE ... RETURNING.
const alertColumns = `id, device_id, dispositivo, tipo, severidad, estado, inicio, resolved_at, resolution_source,
  (SELECT t.id FROM tickets t WHERE t.alert_id = alerts.id) AS ticket_id, interfaz`

func scanAlert(row rowScanner) (alerts.Alert, error) {
	var alert alerts.Alert
	err := row.Scan(&alert.ID, &alert.DeviceID, &alert.Device, &alert.Type, &alert.Severity, &alert.State, &alert.StartedAt, &alert.ResolvedAt, &alert.Resolution, &alert.TicketID, &alert.Interface)
	if errors.Is(err, pgx.ErrNoRows) {
		return alert, alerts.ErrNotFound
	}
	return alert, err
}

func (s *AlertStore) List(ctx context.Context, query alerts.Query) ([]alerts.Alert, error) {
	rows, err := s.pool.Query(ctx, `
SELECT `+alertColumns+` FROM alerts
WHERE ($1::bigint IS NULL OR device_id=$1)
  AND ($2::text='' OR severidad=$2)
  AND ($3::text='' OR estado=$3)
  AND ($4::bigint IS NULL OR id<$4)
ORDER BY id DESC LIMIT $5`, query.DeviceID, query.Severity, query.State, query.Cursor, query.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]alerts.Alert, 0)
	for rows.Next() {
		item, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *AlertStore) Get(ctx context.Context, id int64) (alerts.Alert, error) {
	return scanAlert(s.pool.QueryRow(ctx, `SELECT `+alertColumns+` FROM alerts WHERE id=$1`, id))
}

// Resolve bloquea la alerta para saber si de verdad pasa de abierta a
// resuelta: solo esa transición notifica. Repetir el PATCH no crea otra.
func (s *AlertStore) Resolve(ctx context.Context, id, actorID int64) (alerts.Alert, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return alerts.Alert{}, err
	}
	defer tx.Rollback(ctx)

	var previous string
	err = tx.QueryRow(ctx, `SELECT estado FROM alerts WHERE id=$1 FOR UPDATE`, id).Scan(&previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return alerts.Alert{}, alerts.ErrNotFound
	}
	if err != nil {
		return alerts.Alert{}, err
	}
	alert, err := scanAlert(tx.QueryRow(ctx, `
UPDATE alerts SET resolved_at=CASE WHEN estado='abierta' THEN GREATEST(inicio,now()) ELSE resolved_at END,
 resolution_source=CASE WHEN estado='abierta' THEN $2 ELSE resolution_source END,
 estado='resuelta'
WHERE id=$1 RETURNING `+alertColumns, id, alerts.ResolvedManually))
	if err != nil {
		return alerts.Alert{}, err
	}
	if previous == "abierta" {
		if err := notifyAlertsResolved(ctx, tx, []int64{id}, &actorID); err != nil {
			return alerts.Alert{}, err
		}
		if err := appendAudit(ctx, tx, "alerta", "resolver", id, auditDetail{"dispositivo": alert.Device}); err != nil {
			return alerts.Alert{}, err
		}
	}
	return alert, tx.Commit(ctx)
}

func resolveAvailabilityAlerts(ctx context.Context, tx pgx.Tx, id int64, observedAt time.Time) error {
	rows, err := tx.Query(ctx, `UPDATE alerts
SET estado='resuelta', resolved_at=GREATEST(inicio,$3::timestamptz), resolution_source=$4
WHERE device_id=$1 AND tipo=$2 AND estado='abierta' RETURNING id`, id, alerts.AvailabilityOutage, observedAt, alerts.ResolvedAutomatically)
	if err != nil {
		return err
	}
	resolved, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	return alertsResolvedAutomatically(ctx, tx, resolved)
}

// The caller holds the device row lock. Two writers therefore cannot confirm
// the same incident against the same prior state.
func openAvailabilityAlert(ctx context.Context, tx pgx.Tx, id int64, name string, sampledAt, updatedAt time.Time, threshold int, sampleID int64) error {
	rows, err := tx.Query(ctx, `
WITH baseline AS (
  SELECT id,sampled_at FROM metric_samples
  WHERE device_id=$1 AND sampled_at >= $4 AND available IS TRUE AND diagnostic_code='ok'
    AND (sampled_at,id) < ($3,$6)
  ORDER BY sampled_at DESC,id DESC LIMIT 1
), recent AS (
  SELECT m.available, m.diagnostic_code
  FROM metric_samples m CROSS JOIN baseline b
  WHERE m.device_id=$1 AND m.diagnostic_code IS NOT NULL
    AND (m.sampled_at,m.id) > (b.sampled_at,b.id)
    AND (m.sampled_at,m.id) <= ($3,$6)
  ORDER BY m.sampled_at DESC,m.id DESC LIMIT $5
), opened AS (
  INSERT INTO alerts(device_id,dispositivo,tipo,severidad,inicio)
  SELECT $1,$2,$7,$9,$3 FROM baseline b
  WHERE (SELECT count(*) FROM recent WHERE available IS FALSE AND diagnostic_code IN ('timeout','unreachable')) = $5
    AND NOT EXISTS (
      SELECT 1 FROM alerts WHERE device_id=$1 AND tipo=$7 AND (estado='abierta' OR inicio>b.sampled_at)
    )
  RETURNING id,dispositivo
), ticket AS (
  INSERT INTO tickets(titulo,descripcion,prioridad,alert_id)
  SELECT 'Caída de disponibilidad · ' || left(dispositivo,155),
    'Ticket automático de la alerta #' || id, 'Alta',id FROM opened
  ON CONFLICT (alert_id) DO NOTHING
  RETURNING id,alert_id
), notified AS (
INSERT INTO notifications(user_id,tipo,titulo,mensaje,alert_id,ticket_id)
SELECT u.id,$8,'Alerta crítica: ' || o.dispositivo,
  'El equipo dejó de responder.' || COALESCE(' Se abrió el ticket #' || t.id || '.', ''),
  o.id,t.id
FROM opened o LEFT JOIN ticket t ON t.alert_id=o.id CROSS JOIN users u
WHERE u.active
ORDER BY u.id
)
SELECT id FROM opened`, id, name, sampledAt, updatedAt, threshold, sampleID, alerts.AvailabilityOutage, notifications.AlertOpened, alerts.LevelCritical)
	if err != nil {
		return err
	}
	opened, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	events := make([]whatsAppEvent, 0, len(opened))
	for _, alertID := range opened {
		events = append(events, whatsAppEvent{alertID: alertID, level: alerts.LevelCritical})
	}
	return enqueueWhatsApp(ctx, tx, events)
}
