package storage

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"

	"github.com/jackc/pgx/v5"
)

// Lock the device by updating it before recording its observation. A result
// for an edited device is stale. Any alert changes commit with its sample.
func (s *DeviceStore) RecordAvailability(ctx context.Context, target devices.ProbeTarget, sample monitoring.AvailabilitySample, state string, threshold int) error {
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
	cpu, memoryPercent, memoryDetail, interfaces, err := sampleMetricsParams(sample)
	if err != nil {
		return err
	}
	// interfaces conserva '{}' (su valor por defecto) cuando no se midieron.
	err = tx.QueryRow(ctx, `INSERT INTO metric_samples(device_id,sampled_at,available,diagnostic_code,
		cpu_percent,memory_percent,memory_detail,interfaces)
		VALUES ($1,$2,$3,$4,$5,$6,$7,COALESCE($8::jsonb,'{}'::jsonb)) RETURNING id,sampled_at`,
		target.DeviceID, sample.SampledAt, sample.Available, sample.DiagnosticCode,
		cpu, memoryPercent, memoryDetail, interfaces).Scan(&sampleID, &sampledAt)
	if err != nil {
		return err
	}
	if threshold > 0 && sample.Available != nil {
		if *sample.Available {
			err = resolveAvailabilityAlerts(ctx, tx, target.DeviceID, sampledAt)
		} else {
			err = openAvailabilityAlert(ctx, tx, target.DeviceID, name, sampledAt, target.UpdatedAt, threshold, sampleID)
		}
		if err != nil {
			return err
		}
	}
	recorded := recordedSample{
		deviceID: target.DeviceID, name: name, updatedAt: target.UpdatedAt, sampleID: sampleID, sampledAt: sampledAt,
		values: map[string]*float64{alerts.MetricCPU: cpu, alerts.MetricMemory: memoryPercent},
	}
	if err := evaluateUsageAlerts(ctx, tx, recorded); err != nil {
		return err
	}
	if err := evaluateInterfaceAlerts(ctx, tx, recorded, sample.Interfaces); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *DeviceStore) CurrentAvailability(ctx context.Context, id int64) (monitoring.CurrentAvailability, error) {
	var current monitoring.CurrentAvailability
	var sampleID *int64
	var sample monitoring.AvailabilitySample
	var sampledAt *time.Time
	var metrics sampleMetricsRow
	err := s.pool.QueryRow(ctx, `
SELECT d.id,d.estado,m.id,m.sampled_at,m.available,m.diagnostic_code,`+sampleMetricsColumns+`
FROM devices d
LEFT JOIN LATERAL (
  SELECT * FROM metric_samples
  WHERE device_id=d.id ORDER BY sampled_at DESC,id DESC LIMIT 1
) m ON true
WHERE d.id=$1`, id).Scan(&current.DeviceID, &current.State, &sampleID, &sampledAt, &sample.Available, &sample.DiagnosticCode,
		&metrics.cpu, &metrics.memory, &metrics.interfaces)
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
		if err := metrics.apply(&sample); err != nil {
			return current, err
		}
		current.Latest = &sample
	}
	return current, nil
}

func (s *DeviceStore) AvailabilityHistory(ctx context.Context, id int64, query monitoring.HistoryQuery) ([]monitoring.AvailabilitySample, error) {
	rows, err := s.pool.Query(ctx, `
SELECT d.id,m.id,m.sampled_at,m.available,m.diagnostic_code,`+sampleMetricsColumns+`
FROM devices d
LEFT JOIN LATERAL (
  SELECT * FROM metric_samples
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
		var metrics sampleMetricsRow
		if err := rows.Scan(&item.DeviceID, &sampleID, &sampledAt, &item.Available, &item.DiagnosticCode,
			&metrics.cpu, &metrics.memory, &metrics.interfaces); err != nil {
			return nil, err
		}
		if sampleID != nil {
			item.ID = *sampleID
			item.SampledAt = *sampledAt
			if err := metrics.apply(&item); err != nil {
				return nil, err
			}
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

// Columnas de métricas de la muestra m. interfaces solo cuenta si es un
// arreglo: '{}' es el valor de las muestras sin medición.
const sampleMetricsColumns = `m.cpu_percent, m.memory_detail,
  CASE WHEN jsonb_typeof(m.interfaces)='array' THEN m.interfaces END`

type sampleMetricsRow struct {
	cpu        *float64
	memory     []byte
	interfaces []byte
}

func (r sampleMetricsRow) apply(sample *monitoring.AvailabilitySample) error {
	if r.cpu != nil {
		cpu := int(math.Round(*r.cpu))
		sample.CPU = &cpu
	}
	if r.memory != nil {
		var memory monitoring.Memory
		if err := json.Unmarshal(r.memory, &memory); err != nil {
			return err
		}
		sample.Memory = &memory
	}
	if r.interfaces != nil {
		interfaces := make([]monitoring.Interface, 0)
		if err := json.Unmarshal(r.interfaces, &interfaces); err != nil {
			return err
		}
		sample.Interfaces = interfaces
	}
	return nil
}

func sampleMetricsParams(sample monitoring.AvailabilitySample) (cpu, memoryPercent *float64, memoryDetail, interfaces []byte, err error) {
	if sample.CPU != nil {
		value := float64(*sample.CPU)
		cpu = &value
	}
	if sample.Memory != nil {
		memoryPercent = &sample.Memory.Percent
		if memoryDetail, err = json.Marshal(sample.Memory); err != nil {
			return
		}
	}
	if sample.Interfaces != nil {
		interfaces, err = json.Marshal(sample.Interfaces)
	}
	return
}
