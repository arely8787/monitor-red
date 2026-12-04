package storage

import (
	"context"
	"errors"
	"time"

	"monitor-red/backend/internal/alerts"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AlertStore struct{ pool *pgxpool.Pool }

func NewAlertStore(pool *pgxpool.Pool) *AlertStore { return &AlertStore{pool: pool} }

// tickets.alert_id es único: la subconsulta devuelve como máximo un ticket.
// Se usa una subconsulta y no un JOIN para poder reutilizarla en UPDATE ... RETURNING.
const alertColumns = `id, device_id, dispositivo, tipo, severidad, estado, inicio, resolved_at, resolution_source,
  (SELECT t.id FROM tickets t WHERE t.alert_id = alerts.id) AS ticket_id`

func scanAlert(row rowScanner) (alerts.Alert, error) {
	var alert alerts.Alert
	err := row.Scan(&alert.ID, &alert.DeviceID, &alert.Device, &alert.Type, &alert.Severity, &alert.State, &alert.StartedAt, &alert.ResolvedAt, &alert.Resolution, &alert.TicketID)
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

func (s *AlertStore) Resolve(ctx context.Context, id int64) (alerts.Alert, error) {
	return scanAlert(s.pool.QueryRow(ctx, `
UPDATE alerts SET resolved_at=CASE WHEN estado='abierta' THEN GREATEST(inicio,now()) ELSE resolved_at END,
 resolution_source=CASE WHEN estado='abierta' THEN $2 ELSE resolution_source END,
 estado='resuelta'
WHERE id=$1 RETURNING `+alertColumns, id, alerts.ResolvedManually))
}

func resolveAvailabilityAlerts(ctx context.Context, tx pgx.Tx, id int64, observedAt time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE alerts
SET estado='resuelta', resolved_at=GREATEST(inicio,$3::timestamptz), resolution_source=$4
WHERE device_id=$1 AND tipo=$2 AND estado='abierta'`, id, alerts.AvailabilityOutage, observedAt, alerts.ResolvedAutomatically)
	return err
}

// The caller holds the device row lock. Two writers therefore cannot confirm
// the same incident against the same prior state.
func openAvailabilityAlert(ctx context.Context, tx pgx.Tx, id int64, name string, sampledAt, updatedAt time.Time, threshold int, sampleID int64) error {
	_, err := tx.Exec(ctx, `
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
  SELECT $1,$2,$7,'critica',$3 FROM baseline b
  WHERE (SELECT count(*) FROM recent WHERE available IS FALSE AND diagnostic_code IN ('timeout','unreachable')) = $5
    AND NOT EXISTS (
      SELECT 1 FROM alerts WHERE device_id=$1 AND tipo=$7 AND (estado='abierta' OR inicio>b.sampled_at)
    )
  RETURNING id,dispositivo
)
INSERT INTO tickets(titulo,descripcion,prioridad,alert_id)
SELECT 'Caída de disponibilidad · ' || left(dispositivo,155),
  'Ticket automático de la alerta #' || id, 'Alta',id FROM opened
ON CONFLICT (alert_id) DO NOTHING`, id, name, sampledAt, updatedAt, threshold, sampleID, alerts.AvailabilityOutage)
	return err
}
