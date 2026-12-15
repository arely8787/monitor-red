package storage

import (
	"context"
	"errors"
	"strings"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/whatsapp"

	"github.com/jackc/pgx/v5"
)

// whatsAppSettingsAuditID distingue en la bitácora los ajustes de WhatsApp de
// los del monitoreo (recurso configuracion, ID 1).
const whatsAppSettingsAuditID = 2

const selectWhatsAppSettings = `SELECT activo, niveles, antispam_minutos FROM whatsapp_ajustes WHERE id=1`

func scanWhatsAppSettings(row rowScanner) (whatsapp.Ajustes, error) {
	var a whatsapp.Ajustes
	err := row.Scan(&a.Activo, &a.Niveles, &a.AntispamMinutos)
	return a, err
}

func readWhatsAppSettings(ctx context.Context, q querier) (whatsapp.Ajustes, error) {
	return scanWhatsAppSettings(q.QueryRow(ctx, selectWhatsAppSettings))
}

func whatsAppSettingsAuditFields(a whatsapp.Ajustes) auditDetail {
	return auditDetail{
		"activo": a.Activo, "niveles": strings.Join(a.Niveles, ", "), "antispamMinutos": a.AntispamMinutos,
	}
}

func (s *WhatsAppHistoryStore) Ajustes(ctx context.Context) (whatsapp.Ajustes, error) {
	return readWhatsAppSettings(ctx, s.pool)
}

// EditarAjustes aplica los cambios sobre la fila bloqueada, así dos admins (en
// app1 y app2) no se pisan campos distintos.
func (s *WhatsAppHistoryStore) EditarAjustes(ctx context.Context, changes whatsapp.CambiosAjustes) (whatsapp.Ajustes, error) {
	if _, ok := audit.ActorFromContext(ctx); !ok {
		return whatsapp.Ajustes{}, errors.New("falta el actor de auditoría de los ajustes de WhatsApp")
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return whatsapp.Ajustes{}, err
	}
	defer tx.Rollback(ctx)
	before, err := scanWhatsAppSettings(tx.QueryRow(ctx, selectWhatsAppSettings+` FOR UPDATE`))
	if err != nil {
		return whatsapp.Ajustes{}, err
	}
	after := before
	if changes.Activo != nil {
		after.Activo = *changes.Activo
	}
	if changes.Niveles != nil {
		after.Niveles = *changes.Niveles
	}
	if changes.AntispamMinutos != nil {
		after.AntispamMinutos = *changes.AntispamMinutos
	}
	diff := diffAuditFields(whatsAppSettingsAuditFields(before), whatsAppSettingsAuditFields(after))
	if len(diff) == 0 {
		return after, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE whatsapp_ajustes SET activo=$1, niveles=$2, antispam_minutos=$3 WHERE id=1`,
		after.Activo, after.Niveles, after.AntispamMinutos); err != nil {
		return whatsapp.Ajustes{}, err
	}
	if err := appendAudit(ctx, tx, "configuracion", "editar_whatsapp", whatsAppSettingsAuditID, auditDetail{"cambios": diff}); err != nil {
		return whatsapp.Ajustes{}, err
	}
	return after, tx.Commit(ctx)
}
