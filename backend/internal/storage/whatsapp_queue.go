package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/whatsapp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WhatsAppQueue es la cola de envío sobre notificaciones_whatsapp.
type WhatsAppQueue struct{ pool *pgxpool.Pool }

func NewWhatsAppQueue(pool *pgxpool.Pool) *WhatsAppQueue { return &WhatsAppQueue{pool: pool} }

type querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func readWhatsAppSettings(ctx context.Context, q querier) (whatsapp.Ajustes, error) {
	var a whatsapp.Ajustes
	err := q.QueryRow(ctx, `SELECT activo, antispam_minutos FROM whatsapp_ajustes WHERE id=1`).Scan(&a.Activo, &a.AntispamMinutos)
	return a, err
}

func (q *WhatsAppQueue) Ajustes(ctx context.Context) (whatsapp.Ajustes, error) {
	return readWhatsAppSettings(ctx, q.pool)
}

// maxErrorLength limita ultimo_error.
const maxErrorLength = 500

func (q *WhatsAppQueue) Procesar(ctx context.Context, enviar func(context.Context, whatsapp.Pendiente) (string, error)) (bool, error) {
	tx, err := q.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	// La fila queda bloqueada hasta el commit: la otra réplica la salta
	// (SKIP LOCKED) y toma la siguiente, así cada mensaje sale una sola vez.
	var p whatsapp.Pendiente
	var params []byte
	err = tx.QueryRow(ctx, `SELECT id, telefono, mensaje, parametros, intentos FROM notificaciones_whatsapp
WHERE estado_envio='pendiente' AND siguiente_intento <= now()
ORDER BY siguiente_intento, id
LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&p.ID, &p.Telefono, &p.Mensaje.Texto, &params, &p.Intentos)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, tx.Commit(ctx)
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(params, &p.Mensaje.Parametros); err != nil {
		return false, err
	}

	externalID, sendErr := enviar(ctx, p)
	attempts := p.Intentos + 1
	if sendErr == nil {
		_, err = tx.Exec(ctx, `UPDATE notificaciones_whatsapp
SET estado_envio='enviado', enviado_en=now(), intentos=$2, id_externo=NULLIF($3,''), ultimo_error=NULL, actualizado_en=now()
WHERE id=$1`, p.ID, attempts, externalID)
	} else {
		if ctx.Err() != nil {
			return false, ctx.Err() // apagado: la fila sigue pendiente sin gastar un intento
		}
		message := sendErr.Error()
		if utf8.RuneCountInString(message) > maxErrorLength {
			message = string([]rune(message)[:maxErrorLength-1]) + "…"
		}
		wait, final := whatsapp.Reintento(attempts)
		state := "pendiente"
		if final {
			state = "fallido"
		}
		_, err = tx.Exec(ctx, `UPDATE notificaciones_whatsapp
SET estado_envio=$2, intentos=$3, ultimo_error=$4, siguiente_intento=now() + make_interval(secs => $5), actualizado_en=now()
WHERE id=$1`, p.ID, state, attempts, message, wait.Seconds())
	}
	if err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func (q *WhatsAppQueue) DescartarPendientes(ctx context.Context, motivo string) (int64, error) {
	tag, err := q.pool.Exec(ctx, `UPDATE notificaciones_whatsapp
SET estado_envio='fallido', ultimo_error=$1, actualizado_en=now()
WHERE estado_envio='pendiente'`, motivo)
	return tag.RowsAffected(), err
}

// whatsAppEvent es una alerta que acaba de abrirse (nivel de la alerta) o de
// resolverse sola (estable).
type whatsAppEvent struct {
	alertID     int64
	level       string
	description string // opcional; vacía usa la del tipo de alerta
}

// enqueueWhatsApp inserta una fila pendiente por cada usuario activo con
// WhatsApp activado y teléfono, en la transacción que abrió o resolvió la
// alerta. Los ajustes se leen de la base en esa misma transacción:
//   - con el switch apagado no se encola nada;
//   - anti-spam: si la misma alerta (tipo e interfaz) del mismo equipo ya se le
//     notificó a esa persona en los últimos N minutos, no se repite;
//   - el aviso estable solo se encola a quien se le encoló la apertura de esa
//     misma alerta: si la apertura se saltó (anti-spam, switch apagado o
//     WhatsApp desactivado en ese momento), tampoco se manda el estable.
//
// El índice único por alerta, usuario y nivel impide encolar dos veces lo mismo.
func enqueueWhatsApp(ctx context.Context, tx pgx.Tx, events []whatsAppEvent) error {
	if len(events) == 0 {
		return nil
	}
	settings, err := readWhatsAppSettings(ctx, tx)
	if err != nil || !settings.Activo {
		return err
	}
	type recipient struct {
		id    int64
		phone string
	}
	rows, err := tx.Query(ctx, `SELECT id, telefono_whatsapp FROM users
WHERE active AND whatsapp_activo AND telefono_whatsapp IS NOT NULL ORDER BY id`)
	if err != nil {
		return err
	}
	recipients, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (recipient, error) {
		var r recipient
		return r, row.Scan(&r.id, &r.phone)
	})
	if err != nil || len(recipients) == 0 {
		return err
	}

	for _, event := range events {
		var deviceID *int64
		var interfaceName, ip *string
		var resolvedAt *time.Time
		aviso := whatsapp.Aviso{Nivel: event.level, Descripcion: event.description}
		err := tx.QueryRow(ctx, `SELECT a.tipo, a.dispositivo, d.ip, a.interfaz, a.device_id, a.inicio, a.resolved_at
FROM alerts a LEFT JOIN devices d ON d.id=a.device_id WHERE a.id=$1`, event.alertID).
			Scan(&aviso.Tipo, &aviso.Dispositivo, &ip, &interfaceName, &deviceID, &aviso.Hora, &resolvedAt)
		if err != nil {
			return fmt.Errorf("alerta %d para WhatsApp: %w", event.alertID, err)
		}
		if ip != nil {
			aviso.IP = *ip
		}
		if interfaceName != nil {
			aviso.Interfaz = *interfaceName
		}
		if event.level == alerts.LevelStable && resolvedAt != nil {
			aviso.Hora = *resolvedAt
		}
		msg, err := whatsapp.ArmarMensaje(aviso)
		if err != nil {
			return err
		}
		params, err := json.Marshal(msg.Parametros)
		if err != nil {
			return err
		}
		for _, r := range recipients {
			if event.level == alerts.LevelStable {
				var notifiedOpening bool
				if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notificaciones_whatsapp
  WHERE alerta_id=$1 AND usuario_id=$2 AND nivel<>'estable')`, event.alertID, r.id).Scan(&notifiedOpening); err != nil {
					return err
				}
				if !notifiedOpening {
					continue
				}
			} else if settings.AntispamMinutos > 0 {
				var recent bool
				if err := tx.QueryRow(ctx, `SELECT EXISTS (
  SELECT 1 FROM notificaciones_whatsapp n JOIN alerts p ON p.id=n.alerta_id
  WHERE n.usuario_id=$1 AND n.nivel<>'estable' AND p.id<>$2
    AND p.device_id=$3 AND p.tipo=$4 AND p.interfaz IS NOT DISTINCT FROM $5
    AND n.creado_en > now() - make_interval(mins => $6))`,
					r.id, event.alertID, deviceID, aviso.Tipo, interfaceName, settings.AntispamMinutos).Scan(&recent); err != nil {
					return err
				}
				if recent {
					continue
				}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO notificaciones_whatsapp
  (alerta_id,usuario_id,telefono,nivel,descripcion,recomendacion,mensaje,parametros)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (alerta_id,usuario_id,nivel) WHERE alerta_id IS NOT NULL AND usuario_id IS NOT NULL DO NOTHING`,
				event.alertID, r.id, r.phone, event.level, msg.Parametros[2], msg.Parametros[4], msg.Texto, params); err != nil {
				return err
			}
		}
	}
	return nil
}

// alertsResolvedAutomatically avisa en la campana y encola el WhatsApp estable
// de las alertas que el monitoreo acaba de resolver.
func alertsResolvedAutomatically(ctx context.Context, tx pgx.Tx, ids []int64) error {
	if err := notifyAlertsResolved(ctx, tx, ids, nil); err != nil {
		return err
	}
	events := make([]whatsAppEvent, 0, len(ids))
	for _, id := range ids {
		events = append(events, whatsAppEvent{alertID: id, level: alerts.LevelStable})
	}
	return enqueueWhatsApp(ctx, tx, events)
}
