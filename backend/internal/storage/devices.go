package storage

import (
	"context"
	"errors"
	"time"

	"monitor-red/backend/internal/devices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeviceStore struct{ pool *pgxpool.Pool }

func NewDeviceStore(pool *pgxpool.Pool) *DeviceStore { return &DeviceStore{pool: pool} }

const deviceColumns = `id, nombre, ip, tipo, ubicacion, estado, metodo,
  COALESCE(NULLIF(fabricante, ''), '—'), COALESCE(NULLIF(modelo, ''), '—'), updated_at`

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
	item, err := scanDevice(s.pool.QueryRow(ctx, `INSERT INTO devices
  (nombre, ip, tipo, ubicacion, fabricante, modelo, metodo, descripcion, estado)
  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'desconocido') RETURNING `+deviceColumns,
		input.Nombre, input.IP, input.Tipo, input.Ubicacion, input.Fabricante, input.Modelo, input.Metodo, input.Descripcion))
	return item, mapError(err)
}

func (s *DeviceStore) Update(ctx context.Context, id int64, input devices.Input) (devices.Device, error) {
	item, err := scanDevice(s.pool.QueryRow(ctx, `UPDATE devices SET
  nombre=$2, ip=$3, tipo=$4, ubicacion=$5, fabricante=$6, modelo=$7,
  metodo=$8, descripcion=$9, updated_at=NOW() WHERE id=$1 RETURNING `+deviceColumns,
		id, input.Nombre, input.IP, input.Tipo, input.Ubicacion, input.Fabricante, input.Modelo, input.Metodo, input.Descripcion))
	return item, mapError(err)
}

func (s *DeviceStore) Delete(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM devices WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return devices.ErrNotFound
	}
	return nil
}

type rowScanner interface{ Scan(...any) error }

func scanDevice(row rowScanner) (devices.Device, error) {
	var item devices.Device
	var updatedAt time.Time
	err := row.Scan(&item.ID, &item.Nombre, &item.IP, &item.Tipo, &item.Ubicacion, &item.Estado,
		&item.Metodo, &item.Fabricante, &item.Modelo, &updatedAt)
	if err != nil {
		return devices.Device{}, err
	}
	item.UltimoPing = devices.Timestamp(updatedAt)
	// No hay monitoreo real en esta fase; el contrato de la UI exige estas métricas.
	item.CPU, item.Memoria, item.Uptime = 0, 0, 0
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
