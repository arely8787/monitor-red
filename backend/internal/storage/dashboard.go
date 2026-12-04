package storage

import (
	"context"
	"time"

	"monitor-red/backend/internal/dashboard"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DashboardStore struct{ pool *pgxpool.Pool }

func NewDashboardStore(pool *pgxpool.Pool) *DashboardStore { return &DashboardStore{pool: pool} }

// width_bucket con los inicios de los intervalos devuelve 1 para el primero y
// len(starts) para el último; las muestras se acotan antes a [starts[0], end).
const dashboardSeriesQuery = `
SELECT width_bucket(sampled_at, $1::timestamptz[]) AS bucket,
       count(*) FILTER (WHERE available) AS available,
       count(*) AS measured
FROM metric_samples
WHERE sampled_at >= $2 AND sampled_at < $3 AND available IS NOT NULL
GROUP BY bucket`

func (s *DashboardStore) Snapshot(ctx context.Context, starts []time.Time, end time.Time) (dashboard.Snapshot, error) {
	snapshot := dashboard.Snapshot{Buckets: make([]dashboard.Bucket, len(starts))}
	// Una sola foto de la base para que los conteos sean coherentes entre sí.
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return snapshot, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `SELECT estado, count(*) FROM devices GROUP BY estado`)
	if err != nil {
		return snapshot, err
	}
	for rows.Next() {
		var state string
		var n int
		if err := rows.Scan(&state, &n); err != nil {
			rows.Close()
			return snapshot, err
		}
		snapshot.Devices.Count(state, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return snapshot, err
	}

	if err := tx.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE estado='abierta'`).Scan(&snapshot.OpenAlerts); err != nil {
		return snapshot, err
	}

	rows, err = tx.Query(ctx, dashboardSeriesQuery, starts, starts[0], end)
	if err != nil {
		return snapshot, err
	}
	defer rows.Close()
	for rows.Next() {
		var bucket, available, measured int
		if err := rows.Scan(&bucket, &available, &measured); err != nil {
			return snapshot, err
		}
		if bucket >= 1 && bucket <= len(starts) {
			snapshot.Buckets[bucket-1] = dashboard.Bucket{Available: available, Measured: measured}
		}
	}
	if err := rows.Err(); err != nil {
		return snapshot, err
	}
	return snapshot, tx.Commit(ctx)
}
