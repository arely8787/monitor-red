package storage

import (
	"context"
	"errors"
	"time"

	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"

	"github.com/jackc/pgx/v5"
)

// The update and insert share one statement. A result for a device edited
// during the probe must not replace the state of its new configuration.
func (s *DeviceStore) RecordAvailability(ctx context.Context, target devices.ProbeTarget, sample monitoring.AvailabilitySample, state string) error {
	_, err := s.pool.Exec(ctx, `
WITH observed AS (
  UPDATE devices SET estado=$3 WHERE id=$1 AND updated_at=$2 RETURNING id
)
INSERT INTO metric_samples(device_id,sampled_at,available,diagnostic_code)
SELECT id,$4,$5,$6 FROM observed`, target.DeviceID, target.UpdatedAt, state, sample.SampledAt, sample.Available, sample.DiagnosticCode)
	return err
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
