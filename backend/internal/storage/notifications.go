package storage

import (
	"context"
	"errors"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/notifications"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationStore struct{ pool *pgxpool.Pool }

func NewNotificationStore(pool *pgxpool.Pool) *NotificationStore {
	return &NotificationStore{pool: pool}
}

const notificationColumns = `id,tipo,titulo,mensaje,leida,alert_id,ticket_id,created_at,
  (SELECT a.severidad FROM alerts a WHERE a.id=notifications.alert_id) AS severidad,
  (SELECT w.estado_envio FROM notificaciones_whatsapp w
   WHERE w.alerta_id=notifications.alert_id AND w.usuario_id=notifications.user_id
     AND CASE notifications.tipo WHEN 'alerta_abierta' THEN w.nivel<>'estable'
       WHEN 'alerta_resuelta' THEN w.nivel='estable' ELSE FALSE END
   ORDER BY w.id LIMIT 1) AS whatsapp`

func scanNotification(row rowScanner) (notifications.Notification, error) {
	var n notifications.Notification
	err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Message, &n.Read, &n.AlertID, &n.TicketID, &n.CreatedAt, &n.Severity, &n.WhatsApp)
	if errors.Is(err, pgx.ErrNoRows) {
		return n, notifications.ErrNotFound
	}
	return n, err
}

// List lee la página y el contador en la misma foto de la base, para que
// noLeidas cuadre con los items devueltos.
func (s *NotificationStore) List(ctx context.Context, query notifications.Query) ([]notifications.Notification, int, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `SELECT `+notificationColumns+` FROM notifications
WHERE user_id=$1 AND ($2::boolean IS NULL OR leida=$2) AND ($3::bigint IS NULL OR id<$3)
ORDER BY id DESC LIMIT $4`, query.UserID, query.Read, query.Cursor, query.Limit)
	if err != nil {
		return nil, 0, err
	}
	items := []notifications.Notification{}
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var unread int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id=$1 AND NOT leida`, query.UserID).Scan(&unread); err != nil {
		return nil, 0, err
	}
	return items, unread, tx.Commit(ctx)
}

func (s *NotificationStore) MarkRead(ctx context.Context, userID, id int64) (notifications.Notification, error) {
	return scanNotification(s.pool.QueryRow(ctx, `UPDATE notifications SET leida=TRUE
WHERE id=$1 AND user_id=$2 RETURNING `+notificationColumns, id, userID))
}

func (s *NotificationStore) MarkAllRead(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET leida=TRUE WHERE user_id=$1 AND NOT leida`, userID)
	return err
}

// notifyAlertsResolved avisa a los usuarios activos de cada alerta que acaba
// de pasar de abierta a resuelta. El llamador garantiza esa transición.
func notifyAlertsResolved(ctx context.Context, tx pgx.Tx, alertIDs []int64, actorID *int64) error {
	if len(alertIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
INSERT INTO notifications(user_id,tipo,titulo,mensaje,alert_id,ticket_id)
SELECT u.id,$2,'Alerta resuelta: ' || a.dispositivo,
  CASE WHEN a.resolution_source=$4
    THEN 'La resolvió ' || COALESCE((SELECT nombre FROM users WHERE id=$3), 'un administrador') || '.'
    WHEN a.tipo=$7 THEN 'La interfaz ' || a.interfaz || ' volvió a funcionar.'
    WHEN a.tipo=ANY($5) THEN 'El uso de CPU volvió a la normalidad.'
    WHEN a.tipo=ANY($6) THEN 'El uso de memoria volvió a la normalidad.'
    ELSE 'El monitoreo volvió a ver el equipo disponible.' END,
  a.id,(SELECT t.id FROM tickets t WHERE t.alert_id=a.id)
FROM alerts a CROSS JOIN users u
WHERE a.id=ANY($1) AND u.active
ORDER BY a.id,u.id`, alertIDs, notifications.AlertResolved, actorID, alerts.ResolvedManually,
		[]string{alerts.CPUHigh, alerts.CPUVeryHigh}, []string{alerts.MemoryHigh, alerts.MemoryVeryHigh}, alerts.InterfaceDown)
	return err
}

// notifyTicketAssigned avisa al nuevo responsable, salvo que esté inactivo o
// se haya asignado el ticket a sí mismo.
func notifyTicketAssigned(ctx context.Context, tx pgx.Tx, ticketID, assigneeID, actorID int64) error {
	if assigneeID == actorID {
		return nil
	}
	_, err := tx.Exec(ctx, `
INSERT INTO notifications(user_id,tipo,titulo,mensaje,ticket_id)
SELECT u.id,$3,'Ticket #' || t.id || ' asignado','Se te asignó el ticket "' || t.titulo || '".',t.id
FROM tickets t JOIN users u ON u.id=$2
WHERE t.id=$1 AND u.active`, ticketID, assigneeID, notifications.TicketAssigned)
	return err
}
