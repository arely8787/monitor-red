package storage

import (
	"context"
	"encoding/json"
	"errors"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/notifications"

	"github.com/jackc/pgx/v5"
)

func interfaceStates(list []monitoring.Interface) []alerts.InterfaceState {
	states := make([]alerts.InterfaceState, 0, len(list))
	for _, item := range list {
		states = append(states, alerts.InterfaceState{Name: item.Name, Type: item.Type, Admin: item.AdminStatus, Oper: item.OperStatus})
	}
	return states
}

// evaluateInterfaceAlerts abre y resuelve las alertas interfaz_caida
// comparando la muestra recién guardada con la anterior que midió interfaces,
// de la configuración vigente del equipo. Corre en la transacción de la
// muestra con la fila del equipo bloqueada. Una muestra sin interfaces no
// cambia nada.
func evaluateInterfaceAlerts(ctx context.Context, tx pgx.Tx, sample recordedSample, current []monitoring.Interface) error {
	if current == nil {
		return nil
	}
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT interfaces FROM metric_samples
WHERE device_id=$1 AND jsonb_typeof(interfaces)='array' AND sampled_at >= $2 AND (sampled_at,id) < ($3,$4)
ORDER BY sampled_at DESC,id DESC LIMIT 1`, sample.deviceID, sample.updatedAt, sample.sampledAt, sample.sampleID).Scan(&raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	var previous []monitoring.Interface
	if raw != nil {
		if err := json.Unmarshal(raw, &previous); err != nil {
			return err
		}
	}

	rows, err := tx.Query(ctx, `SELECT interfaz FROM alerts WHERE device_id=$1 AND tipo=$2 AND estado='abierta'`,
		sample.deviceID, alerts.InterfaceDown)
	if err != nil {
		return err
	}
	openNames, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	open := make(map[string]bool, len(openNames))
	for _, name := range openNames {
		open[name] = true
	}

	toOpen, toResolve := alerts.InterfaceChanges(interfaceStates(previous), interfaceStates(current), open)
	for _, item := range toOpen {
		if err := openInterfaceAlert(ctx, tx, sample, item); err != nil {
			return err
		}
	}
	if len(toResolve) == 0 {
		return nil
	}
	rows, err = tx.Query(ctx, `UPDATE alerts
SET estado='resuelta', resolved_at=GREATEST(inicio,$4::timestamptz), resolution_source=$5
WHERE device_id=$1 AND tipo=$2 AND interfaz=ANY($3) AND estado='abierta' RETURNING id`,
		sample.deviceID, alerts.InterfaceDown, toResolve, sample.sampledAt, alerts.ResolvedAutomatically)
	if err != nil {
		return err
	}
	resolved, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	return alertsResolvedAutomatically(ctx, tx, resolved)
}

// openInterfaceAlert crea la alerta de nivel medio, su ticket (prioridad
// Media) y el aviso a cada usuario activo.
func openInterfaceAlert(ctx context.Context, tx pgx.Tx, sample recordedSample, item alerts.InterfaceState) error {
	var alertID int64
	err := tx.QueryRow(ctx, `
WITH opened AS (
  INSERT INTO alerts(device_id,dispositivo,tipo,severidad,inicio,interfaz)
  VALUES ($1,$2,$3,$4,$5,$6)
  RETURNING id,dispositivo,interfaz
), message AS (
  SELECT 'La interfaz ' || interfaz || ' dejó de funcionar (estado ' || $7::text || ').' AS text FROM opened
), ticket AS (
  INSERT INTO tickets(titulo,descripcion,prioridad,alert_id)
  SELECT 'Interfaz caída · ' || left(interfaz,40) || ' · ' || left(dispositivo,130),
    'Ticket automático de la alerta #' || id || '. ' || (SELECT text FROM message), 'Media', id
  FROM opened
  ON CONFLICT (alert_id) DO NOTHING
  RETURNING id,alert_id
), notified AS (
INSERT INTO notifications(user_id,tipo,titulo,mensaje,alert_id,ticket_id)
SELECT u.id,$8,$9::text || ': ' || o.dispositivo,
  (SELECT text FROM message) || COALESCE(' Se abrió el ticket #' || t.id || '.', ''),
  o.id,t.id
FROM opened o LEFT JOIN ticket t ON t.alert_id=o.id CROSS JOIN users u
WHERE u.active
ORDER BY u.id
)
SELECT id FROM opened`, sample.deviceID, sample.name, alerts.InterfaceDown, alerts.LevelMedium, sample.sampledAt,
		item.Name, *item.Oper, notifications.AlertOpened, levelTitles[alerts.LevelMedium]).Scan(&alertID)
	if err != nil {
		return err
	}
	return enqueueWhatsApp(ctx, tx, []whatsAppEvent{whatsAppEvent{alertID: alertID, level: alerts.LevelMedium}})
}
