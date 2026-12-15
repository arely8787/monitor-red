package storage

import (
	"context"
	"fmt"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/whatsapp"

	"github.com/jackc/pgx/v5"
)

// whatsAppCleanupLock identifica el candado de la limpieza en PostgreSQL.
const whatsAppCleanupLock int64 = 0x77615F6C696D70 // "wa_limp"

// Limpiar borra del historial los registros con más de dias días. Todo va en
// una transacción: el candado (si lo tiene la otra réplica, esta no espera), la
// marca del día, el borrado y la entrada de la bitácora con el actor de
// sistema. Si algo falla no queda nada a medias y se reintenta después.
func (q *WhatsAppQueue) Limpiar(ctx context.Context, dias int) (whatsapp.Limpieza, error) {
	var result whatsapp.Limpieza
	if dias < whatsapp.RetencionDiasMinima || dias > whatsapp.RetencionDiasMaxima {
		return result, fmt.Errorf("retención fuera de rango: %d días", dias)
	}
	tx, err := q.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)

	var locked bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, whatsAppCleanupLock).Scan(&locked); err != nil || !locked {
		return result, err
	}
	// El candado evita que corran a la vez; la marca, que la segunda réplica
	// repita la limpieza del día cuando la primera ya terminó.
	mark, err := tx.Exec(ctx, `UPDATE whatsapp_ajustes SET ultima_limpieza=now()
WHERE id=1 AND (ultima_limpieza IS NULL
  OR (ultima_limpieza AT TIME ZONE $1)::date < (now() AT TIME ZONE $1)::date)`, whatsapp.ZonaHoraria)
	if err != nil || mark.RowsAffected() == 0 {
		return result, err
	}
	deleted, err := tx.Exec(ctx, `DELETE FROM notificaciones_whatsapp WHERE creado_en < now() - make_interval(days => $1)`, dias)
	if err != nil {
		return result, err
	}
	// recurso_id 0: la limpieza no corresponde a un registro en particular.
	if err := appendAudit(audit.WithActor(ctx, audit.Sistema), tx, "notificacion_whatsapp", "limpiar", 0,
		auditDetail{"eliminados": deleted.RowsAffected(), "retencionDias": dias}); err != nil {
		return result, err
	}
	if err := tx.Commit(ctx); err != nil {
		return result, err
	}
	return whatsapp.Limpieza{Ejecutada: true, Eliminados: deleted.RowsAffected()}, nil
}
