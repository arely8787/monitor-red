package storage

import (
	"context"
	"errors"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/reports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportStore struct{ pool *pgxpool.Pool }

func NewReportStore(pool *pgxpool.Pool) *ReportStore { return &ReportStore{pool: pool} }

// Con desde y hasta truncados a milisegundos, "inicio < hasta + 1 ms" y
// "resolved_at >= desde" equivalen a comparar las fechas truncadas, como
// hace el cálculo en reports.Incidents.
const reportQuery = `
SELECT ` + alertColumns + ` FROM alerts
WHERE tipo = $1
  AND inicio < $2::timestamptz + interval '1 millisecond'
  AND (resolved_at IS NULL OR resolved_at >= $3)
  AND ($4::bigint IS NULL OR device_id = $4)
ORDER BY inicio DESC, id DESC`

// Load lee las alertas y el cursor en una sola foto de la base.
func (s *ReportStore) Load(ctx context.Context, query reports.Query) (reports.Data, error) {
	var data reports.Data
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return data, err
	}
	defer tx.Rollback(ctx)

	if query.Cursor != nil {
		var start time.Time
		err := tx.QueryRow(ctx, `SELECT inicio FROM alerts WHERE id = $1`, *query.Cursor).Scan(&start)
		if errors.Is(err, pgx.ErrNoRows) {
			return data, reports.ErrCursorNotFound
		}
		if err != nil {
			return data, err
		}
		data.CursorStart = &start
	}

	rows, err := tx.Query(ctx, reportQuery, alerts.AvailabilityOutage, query.Until, query.From, query.DeviceID)
	if err != nil {
		return data, err
	}
	defer rows.Close()
	data.Alerts = make([]alerts.Alert, 0)
	for rows.Next() {
		item, err := scanAlert(rows)
		if err != nil {
			return data, err
		}
		data.Alerts = append(data.Alerts, item)
	}
	if err := rows.Err(); err != nil {
		return data, err
	}
	return data, tx.Commit(ctx)
}
