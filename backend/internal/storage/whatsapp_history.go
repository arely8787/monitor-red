package storage

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/whatsapp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WhatsAppHistoryStore es el historial de notificaciones_whatsapp para la API.
type WhatsAppHistoryStore struct{ pool *pgxpool.Pool }

func NewWhatsAppHistoryStore(pool *pgxpool.Pool) *WhatsAppHistoryStore {
	return &WhatsAppHistoryStore{pool: pool}
}

// El dispositivo sale de la alerta; si se eliminó, de lo que decía el mensaje.
const whatsAppColumns = `n.id,n.alerta_id,a.device_id,COALESCE(a.dispositivo,n.parametros->>1),n.usuario_id,u.nombre,
 n.telefono,n.nivel,n.descripcion,n.estado_envio,n.intentos,n.ultimo_error,n.estado_atencion,n.nota,
 n.creado_en,n.enviado_en,n.actualizado_en,n.recomendacion,n.mensaje,n.id_externo`
const whatsAppJoins = `
LEFT JOIN alerts a ON a.id=n.alerta_id
LEFT JOIN users u ON u.id=n.usuario_id`

func scanWhatsApp(row rowScanner) (whatsapp.Detalle, error) {
	var d whatsapp.Detalle
	err := row.Scan(&d.ID, &d.AlertaID, &d.DeviceID, &d.Dispositivo, &d.UsuarioID, &d.UsuarioNombre,
		&d.Telefono, &d.Nivel, &d.Descripcion, &d.EstadoEnvio, &d.Intentos, &d.UltimoError, &d.EstadoAtencion, &d.Nota,
		&d.CreadoEn, &d.EnviadoEn, &d.ActualizadoEn, &d.Recomendacion, &d.Mensaje, &d.IDExterno)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, whatsapp.ErrNoEncontrado
	}
	d.Telefono = whatsapp.Enmascarar(d.Telefono)
	d.CreadoEn, d.ActualizadoEn = d.CreadoEn.UTC(), d.ActualizadoEn.UTC()
	if d.EnviadoEn != nil {
		d.EnviadoEn = new(d.EnviadoEn.UTC())
	}
	return d, err
}

func (s *WhatsAppHistoryStore) Listar(ctx context.Context, q whatsapp.Consulta) ([]whatsapp.Registro, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+whatsAppColumns+` FROM notificaciones_whatsapp n`+whatsAppJoins+`
WHERE ($1::bigint IS NULL OR n.usuario_id=$1)
  AND ($2::timestamptz IS NULL OR n.creado_en>=$2) AND ($3::timestamptz IS NULL OR n.creado_en<=$3)
  AND ($4::text='' OR n.nivel=$4) AND ($5::text='' OR n.estado_envio=$5) AND ($6::text='' OR n.estado_atencion=$6)
  AND ($7::bigint IS NULL OR a.device_id=$7) AND ($8::bigint IS NULL OR n.usuario_id=$8)
  AND ($9::bigint IS NULL OR n.id<$9)
ORDER BY n.id DESC LIMIT $10`, q.Propietario, q.Desde, q.Hasta, q.Nivel, q.EstadoEnvio, q.EstadoAtencion,
		q.DeviceID, q.UsuarioID, q.Cursor, q.Limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]whatsapp.Registro, 0)
	for rows.Next() {
		item, err := scanWhatsApp(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item.Registro)
	}
	return items, rows.Err()
}

func getWhatsApp(ctx context.Context, q querier, id int64, owner *int64) (whatsapp.Detalle, error) {
	return scanWhatsApp(q.QueryRow(ctx, `SELECT `+whatsAppColumns+` FROM notificaciones_whatsapp n`+whatsAppJoins+`
WHERE n.id=$1 AND ($2::bigint IS NULL OR n.usuario_id=$2)`, id, owner))
}

func (s *WhatsAppHistoryStore) Obtener(ctx context.Context, id int64, owner *int64) (whatsapp.Detalle, error) {
	return getWhatsApp(ctx, s.pool, id, owner)
}

// lockWhatsApp bloquea la fila y la lee. Si el worker la está enviando, espera
// a que guarde el resultado.
func lockWhatsApp(ctx context.Context, tx pgx.Tx, id int64, owner *int64) (whatsapp.Detalle, error) {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM notificaciones_whatsapp
WHERE id=$1 AND ($2::bigint IS NULL OR usuario_id=$2) FOR UPDATE`, id, owner); err != nil {
		return whatsapp.Detalle{}, err
	}
	return getWhatsApp(ctx, tx, id, owner)
}

// Editar cambia solo el estado de atención y la nota. Sin cambios reales no
// escribe ni deja entrada en la bitácora.
func (s *WhatsAppHistoryStore) Editar(ctx context.Context, id int64, owner *int64, changes whatsapp.Cambios) (whatsapp.Detalle, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return whatsapp.Detalle{}, err
	}
	defer tx.Rollback(ctx)
	item, err := lockWhatsApp(ctx, tx, id, owner)
	if err != nil {
		return whatsapp.Detalle{}, err
	}
	before := auditDetail{"estadoAtencion": item.EstadoAtencion, "nota": item.Nota}
	if changes.EstadoAtencion != nil {
		item.EstadoAtencion = *changes.EstadoAtencion
	}
	if changes.Nota != nil {
		item.Nota = *changes.Nota
	}
	diff := diffAuditFields(before, auditDetail{"estadoAtencion": item.EstadoAtencion, "nota": item.Nota})
	if len(diff) == 0 {
		return item, nil
	}
	if err := tx.QueryRow(ctx, `UPDATE notificaciones_whatsapp SET estado_atencion=$2,nota=$3,actualizado_en=now()
WHERE id=$1 RETURNING actualizado_en`, id, item.EstadoAtencion, item.Nota).Scan(&item.ActualizadoEn); err != nil {
		return whatsapp.Detalle{}, err
	}
	item.ActualizadoEn = item.ActualizadoEn.UTC()
	if err := appendAudit(ctx, tx, "notificacion_whatsapp", "editar", id,
		auditDetail{"dispositivo": item.Dispositivo, "cambios": diff}); err != nil {
		return whatsapp.Detalle{}, err
	}
	return item, tx.Commit(ctx)
}

func (s *WhatsAppHistoryStore) Eliminar(ctx context.Context, id int64) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	item, err := lockWhatsApp(ctx, tx, id, nil)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM notificaciones_whatsapp WHERE id=$1`, id); err != nil {
		return err
	}
	if err := appendAudit(ctx, tx, "notificacion_whatsapp", "eliminar", id, auditDetail{
		"dispositivo": item.Dispositivo, "nivel": item.Nivel, "descripcion": item.Descripcion, "destinatario": item.UsuarioNombre,
		"telefono": item.Telefono, "estadoEnvio": item.EstadoEnvio, "creadoEn": item.CreadoEn,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *WhatsAppHistoryStore) EncolarPrueba(ctx context.Context, userID int64) (whatsapp.Detalle, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return whatsapp.Detalle{}, err
	}
	defer tx.Rollback(ctx)
	settings, err := readWhatsAppSettings(ctx, tx)
	if err != nil {
		return whatsapp.Detalle{}, err
	}
	if !settings.Activo {
		return whatsapp.Detalle{}, whatsapp.ErrDesactivado
	}
	// El bloqueo del usuario evita que dos peticiones a la vez (en app1 y app2)
	// se salten la espera entre pruebas.
	var phone *string
	if err := tx.QueryRow(ctx, `SELECT telefono_whatsapp FROM users WHERE id=$1 FOR NO KEY UPDATE`, userID).Scan(&phone); err != nil {
		return whatsapp.Detalle{}, err
	}
	if phone == nil {
		return whatsapp.Detalle{}, whatsapp.ErrSinTelefono
	}
	msg := whatsapp.ArmarPrueba(time.Now())
	var recent bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notificaciones_whatsapp
WHERE usuario_id=$1 AND alerta_id IS NULL AND parametros->>1=$2 AND creado_en > now()-make_interval(secs => $3))`,
		userID, msg.Parametros[1], whatsapp.EsperaPrueba.Seconds()).Scan(&recent); err != nil {
		return whatsapp.Detalle{}, err
	}
	if recent {
		return whatsapp.Detalle{}, whatsapp.ErrPruebaReciente
	}
	params, err := json.Marshal(msg.Parametros)
	if err != nil {
		return whatsapp.Detalle{}, err
	}
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO notificaciones_whatsapp
  (usuario_id,telefono,nivel,descripcion,recomendacion,mensaje,parametros)
VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`, userID, *phone, alerts.LevelStable,
		msg.Parametros[2], msg.Parametros[4], msg.Texto, params).Scan(&id); err != nil {
		return whatsapp.Detalle{}, err
	}
	item, err := getWhatsApp(ctx, tx, id, &userID)
	if err != nil {
		return whatsapp.Detalle{}, err
	}
	return item, tx.Commit(ctx)
}
