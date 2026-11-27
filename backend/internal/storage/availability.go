package storage

import (
	"context"
	"errors"
	"time"

	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"

	"github.com/jackc/pgx/v5"
)

// Lock the device by updating it before recording its observation. A result
// for an edited device is stale. Any alert changes commit with its sample.
func (s *DeviceStore) RecordAvailability(ctx context.Context, target devices.ProbeTarget, sample monitoring.AvailabilitySample, state string) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var name string
	err = tx.QueryRow(ctx, `UPDATE devices SET estado=$3
		WHERE id=$1 AND updated_at=$2 RETURNING nombre`, target.DeviceID, target.UpdatedAt, state).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	var sampleID int64
	var sampledAt time.Time
	err = tx.QueryRow(ctx, `INSERT INTO metric_samples(device_id,sampled_at,available,diagnostic_code)
		VALUES ($1,$2,$3,$4) RETURNING id,sampled_at`,
		target.DeviceID, sample.SampledAt, sample.Available, sample.DiagnosticCode).Scan(&sampleID, &sampledAt)
	if err != nil {
		return err
	}
	if s.alertFailureThreshold > 0 && sample.Available != nil {
		if *sample.Available {
			err = resolveAvailabilityAlerts(ctx, tx, target.DeviceID, sampledAt)
		} else {
			err = openAvailabilityAlert(ctx, tx, target.DeviceID, name, sampledAt, target.UpdatedAt, s.alertFailureThreshold, sampleID)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *DeviceStore) CurrentAvailability(ctx context.Context, id int64) (monitoring.CurrentAvailability, error) {
	var current monitoring.CurrentAvailability
	var sampleID *int64
	var sample monitoring.AvailabilitySample
	var sampledAt *time.Time
	err := s.pool.QueryRow(ctx, `
SELECT d.id,d.estado,m.id,m.sampled_at,m.available,m.diagnostic_code
FROM devices d
LEFT JOIN LATERAL (
  SELECT id,sampled_at,available,diagnostic_code FROM metric_samples
  WHERE device_id=d.id ORDER BY sampled_at DESC,id DESC LIMIT 1
) m ON true
WHERE d.id=$1`, id).Scan(&current.DeviceID, &current.State, &sampleID, &sampledAt, &sample.Available, &sample.DiagnosticCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return current, devices.ErrNotFound
	}
	if err != nil {
		return current, err
	}
	if sampleID != nil {
		sample.ID = *sampleID
		sample.DeviceID = current.DeviceID
		sample.SampledAt = *sampledAt
		current.Latest = &sample
	}
	return current, nil
}

func (s *DeviceStore) AvailabilityHistory(ctx context.Context, id int64, query monitoring.HistoryQuery) ([]monitoring.AvailabilitySample, error) {
	rows, err := s.pool.Query(ctx, `
SELECT d.id,m.id,m.sampled_at,m.available,m.diagnostic_code
FROM devices d
LEFT JOIN LATERAL (
  SELECT id,sampled_at,available,diagnostic_code FROM metric_samples
  WHERE device_id=d.id AND ($2::timestamptz IS NULL OR sampled_at >= $2)
    AND ($3::timestamptz IS NULL OR sampled_at < $3)
  ORDER BY sampled_at DESC,id DESC LIMIT $4
) m ON true
WHERE d.id=$1
ORDER BY m.sampled_at DESC,m.id DESC`, id, query.From, query.Until, query.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]monitoring.AvailabilitySample, 0)
	found := false
	for rows.Next() {
		found = true
		var item monitoring.AvailabilitySample
		var sampleID *int64
		var sampledAt *time.Time
		if err := rows.Scan(&item.DeviceID, &sampleID, &sampledAt, &item.Available, &item.DiagnosticCode); err != nil {
			return nil, err
		}
		if sampleID != nil {
			item.ID = *sampleID
			item.SampledAt = *sampledAt
			items = append(items, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, devices.ErrNotFound
	}
	return items, nil
}
