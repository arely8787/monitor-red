package storage

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"monitor-red/backend/internal/devices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeviceStore struct {
	pool                  *pgxpool.Pool
	cipher                *devices.CredentialCipher
	alertFailureThreshold int
}

func NewDeviceStore(pool *pgxpool.Pool, cipher *devices.CredentialCipher, alertFailureThreshold int) *DeviceStore {
	return &DeviceStore{pool: pool, cipher: cipher, alertFailureThreshold: alertFailureThreshold}
}

var deviceColumns = fmt.Sprintf(`id, nombre, ip, tipo, ubicacion, descripcion, estado, metodo,
  fabricante, modelo, updated_at,
  restconf_port, restconf_usuario, restconf_insecure_tls,
  CASE WHEN octet_length(restconf_password_ciphertext) >= %d
       THEN substring(restconf_password_ciphertext FOR %d) END,
  (SELECT ms.cpu_percent FROM metric_samples ms WHERE ms.device_id = devices.id
   ORDER BY ms.sampled_at DESC, ms.id DESC LIMIT 1),
  (SELECT ms.memory_percent FROM metric_samples ms WHERE ms.device_id = devices.id
   ORDER BY ms.sampled_at DESC, ms.id DESC LIMIT 1)`, devices.CredentialMinimumSize, devices.CredentialHeaderSize)

func (s *DeviceStore) List(ctx context.Context) ([]devices.Device, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+deviceColumns+` FROM devices ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]devices.Device, 0)
	for rows.Next() {
		item, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *DeviceStore) Get(ctx context.Context, id int64) (devices.Device, error) {
	item, err := scanDevice(s.pool.QueryRow(ctx, `SELECT `+deviceColumns+` FROM devices WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return devices.Device{}, devices.ErrNotFound
	}
	return item, err
}

func (s *DeviceStore) Create(ctx context.Context, input devices.Input) (devices.Device, error) {
	settings := devices.RESTCONF{Port: 443}
	port, username, insecure := restconfFields(input.RESTCONF)
	applyRESTCONF(&settings, port, username, insecure)
	var encrypted []byte
	if input.RESTCONF != nil && input.RESTCONF.Password != "" {
		var err error
		encrypted, err = s.cipher.Encrypt(input.IP, settings, input.RESTCONF.Password)
		if err != nil {
			return devices.Device{}, err
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return devices.Device{}, err
	}
	defer tx.Rollback(ctx)
	item, err := scanDevice(tx.QueryRow(ctx, `INSERT INTO devices
  (nombre, ip, tipo, ubicacion, fabricante, modelo, metodo, descripcion, estado,
   restconf_port, restconf_usuario, restconf_insecure_tls, restconf_password_ciphertext)
  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'desconocido',$9,$10,$11,$12) RETURNING `+deviceColumns,
		input.Nombre, input.IP, input.Tipo, input.Ubicacion, input.Fabricante, input.Modelo, input.Metodo, input.Descripcion,
		settings.Port, settings.Username, settings.InsecureTLS, encrypted))
	if err != nil {
		return devices.Device{}, mapError(err)
	}
	detail := auditDetail{
		"nombre": item.Nombre, "ip": item.IP, "tipo": item.Tipo, "metodo": item.Metodo,
		"ubicacion": item.Ubicacion, "fabricante": item.Fabricante, "modelo": item.Modelo,
	}
	if item.RESTCONF != nil {
		detail["restconf"] = auditDetail{"puerto": item.RESTCONF.Port, "tlsSinVerificar": item.RESTCONF.InsecureTLS}
	}
	if err := appendAudit(ctx, tx, "dispositivo", "crear", item.ID, detail); err != nil {
		return devices.Device{}, err
	}
	return item, tx.Commit(ctx)
}

func (s *DeviceStore) Update(ctx context.Context, id int64, input devices.Input) (devices.Device, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return devices.Device{}, err
	}
	defer tx.Rollback(ctx)
	var old devices.Device
	var oldSettings devices.RESTCONF
	var oldCiphertext []byte
	replacingPassword := input.RESTCONF != nil && input.RESTCONF.Password != ""
	if err := tx.QueryRow(ctx, `SELECT nombre,ip,tipo,ubicacion,descripcion,metodo,fabricante,modelo,
		restconf_port,restconf_usuario,restconf_insecure_tls,
		CASE WHEN $2::boolean THEN restconf_password_ciphertext END
		FROM devices WHERE id=$1 FOR UPDATE`, id, replacingPassword).
		Scan(&old.Nombre, &old.IP, &old.Tipo, &old.Ubicacion, &old.Descripcion, &old.Metodo, &old.Fabricante, &old.Modelo,
			&oldSettings.Port, &oldSettings.Username, &oldSettings.InsecureTLS, &oldCiphertext); err != nil {
		return devices.Device{}, mapError(err)
	}

	port, username, insecure := restconfFields(input.RESTCONF)
	settings := oldSettings
	applyRESTCONF(&settings, port, username, insecure)
	credentials := make([]string, 0, 2)
	if settings.Username != oldSettings.Username {
		credentials = append(credentials, "usuario")
	}
	var encrypted []byte
	if replacingPassword {
		password := input.RESTCONF.Password
		encrypted, err = s.cipher.Encrypt(input.IP, settings, password)
		if err != nil {
			return devices.Device{}, err
		}
		previous, decryptErr := s.cipher.Decrypt(old.IP, oldSettings, oldCiphertext)
		if decryptErr != nil || previous != password {
			credentials = append(credentials, "password")
		}
	}

	item, err := scanDevice(tx.QueryRow(ctx, `UPDATE devices SET
  nombre=$2, ip=$3, tipo=$4, ubicacion=$5, fabricante=$6, modelo=$7,
  metodo=$8, descripcion=$9, updated_at=NOW(),
  restconf_port=COALESCE($10,restconf_port), restconf_usuario=COALESCE($11,restconf_usuario),
  restconf_insecure_tls=COALESCE($12,restconf_insecure_tls),
  restconf_password_ciphertext=COALESCE($13,restconf_password_ciphertext)
  WHERE id=$1 RETURNING `+deviceColumns,
		id, input.Nombre, input.IP, input.Tipo, input.Ubicacion, input.Fabricante, input.Modelo, input.Metodo, input.Descripcion,
		port, username, insecure, encrypted))
	if err != nil {
		return devices.Device{}, mapError(err)
	}
	diff := diffAuditFields(deviceAuditFields(old, oldSettings), deviceAuditFields(item, settings))
	if len(diff) > 0 || len(credentials) > 0 {
		detail := auditDetail{"nombre": item.Nombre, "cambios": diff, "credencialesCambiadas": credentials}
		if err := appendAudit(ctx, tx, "dispositivo", "editar", id, detail); err != nil {
			return devices.Device{}, err
		}
	}
	return item, tx.Commit(ctx)
}

func deviceAuditFields(item devices.Device, settings devices.RESTCONF) auditDetail {
	return auditDetail{
		"nombre": item.Nombre, "ip": item.IP, "tipo": item.Tipo, "ubicacion": item.Ubicacion,
		"descripcion": item.Descripcion, "metodo": item.Metodo, "fabricante": item.Fabricante, "modelo": item.Modelo,
		"restconf.puerto": settings.Port, "restconf.tlsSinVerificar": settings.InsecureTLS,
	}
}

func restconfFields(input *devices.RESTCONFInput) (*int, *string, *bool) {
	if input == nil {
		return nil, nil, nil
	}
	return input.Port, input.Username, input.InsecureTLS
}

func applyRESTCONF(settings *devices.RESTCONF, port *int, username *string, insecure *bool) {
	if port != nil {
		settings.Port = *port
	}
	if username != nil {
		settings.Username = *username
	}
	if insecure != nil {
		settings.InsecureTLS = *insecure
	}
}

func (s *DeviceStore) ProbeTarget(ctx context.Context, id int64) (devices.ProbeTarget, error) {
	var target devices.ProbeTarget
	err := s.pool.QueryRow(ctx, `SELECT id, updated_at, ip, metodo, restconf_port, restconf_usuario,
		restconf_insecure_tls, CASE WHEN metodo='restconf' THEN restconf_password_ciphertext END FROM devices WHERE id=$1`, id).
		Scan(&target.DeviceID, &target.UpdatedAt, &target.Host, &target.Method, &target.RESTCONF.Port, &target.RESTCONF.Username, &target.RESTCONF.InsecureTLS, &target.Ciphertext)
	return target, mapError(err)
}

func (s *DeviceStore) Delete(ctx context.Context, id int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var name, ip string
	if err := tx.QueryRow(ctx, `DELETE FROM devices WHERE id=$1 RETURNING nombre,ip`, id).Scan(&name, &ip); err != nil {
		return mapError(err)
	}
	if err := appendAudit(ctx, tx, "dispositivo", "eliminar", id, auditDetail{"nombre": name, "ip": ip}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type rowScanner interface{ Scan(...any) error }

func scanDevice(row rowScanner) (devices.Device, error) {
	var item devices.Device
	var updatedAt time.Time
	var settings devices.RESTCONF
	var header []byte
	var cpu *float64
	err := row.Scan(&item.ID, &item.Nombre, &item.IP, &item.Tipo, &item.Ubicacion, &item.Descripcion, &item.Estado,
		&item.Metodo, &item.Fabricante, &item.Modelo, &updatedAt, &settings.Port, &settings.Username, &settings.InsecureTLS, &header,
		&cpu, &item.Memoria)
	if err != nil {
		return devices.Device{}, err
	}
	if item.Metodo == "restconf" {
		settings.CredentialsConfigured = devices.CredentialMatches(header, item.IP, settings)
		item.RESTCONF = &settings
	}
	item.UltimoPing = devices.Timestamp(updatedAt)
	if cpu != nil {
		value := int(math.Round(*cpu))
		item.CPU = &value
	}
	// Ningún modelo consultado da el uptime: queda en null (nil).
	return item, nil
}

func mapError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return devices.ErrDuplicateIP
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return devices.ErrNotFound
	}
	return err
}
