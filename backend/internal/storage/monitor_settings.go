package storage

import (
	"context"
	"errors"
	"sync"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/config"
	"monitor-red/backend/internal/monitoring"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MonitorSettingsStore struct {
	pool    *pgxpool.Pool
	update  sync.Mutex
	state   sync.RWMutex
	current monitoring.Settings
	changed chan struct{}
}

const selectMonitorSettings = "SELECT interval_ns, failure_threshold FROM monitor_settings WHERE id=1"

func NewMonitorSettingsStore(ctx context.Context, pool *pgxpool.Pool) (*MonitorSettingsStore, error) {
	var overrides monitoring.SettingsPatch
	if err := pool.QueryRow(ctx, selectMonitorSettings).Scan(&overrides.Interval, &overrides.FailureThreshold); err != nil {
		return nil, errors.New("no se pudo cargar la configuración del monitoreo")
	}
	current, err := config.ResolveMonitorSettings(overrides)
	if err != nil {
		return nil, err
	}
	return &MonitorSettingsStore{pool: pool, current: current, changed: make(chan struct{})}, nil
}

func (s *MonitorSettingsStore) Snapshot() (monitoring.Settings, <-chan struct{}) {
	s.state.RLock()
	defer s.state.RUnlock()
	return s.current, s.changed
}

func (s *MonitorSettingsStore) Patch(ctx context.Context, patch monitoring.SettingsPatch) (monitoring.Settings, error) {
	if _, ok := audit.ActorFromContext(ctx); !ok {
		return monitoring.Settings{}, errors.New("falta el actor de auditoría de configuración")
	}
	s.update.Lock()
	defer s.update.Unlock()

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return monitoring.Settings{}, err
	}
	defer tx.Rollback(ctx)

	var overrides monitoring.SettingsPatch
	if err := tx.QueryRow(ctx, selectMonitorSettings+" FOR UPDATE").Scan(&overrides.Interval, &overrides.FailureThreshold); err != nil {
		return monitoring.Settings{}, err
	}
	// La fila bloqueada aporta los cambios confirmados por cualquier instancia.
	// Los campos sin sobrescritura conservan el respaldo cargado al arrancar.
	before, _ := s.Snapshot()
	if overrides.Interval != nil {
		before.Interval = *overrides.Interval
	}
	if overrides.FailureThreshold != nil {
		before.FailureThreshold = *overrides.FailureThreshold
	}
	after := before
	if patch.Interval != nil && *patch.Interval != before.Interval {
		after.Interval = *patch.Interval
		overrides.Interval = patch.Interval
	}
	if patch.FailureThreshold != nil && *patch.FailureThreshold != before.FailureThreshold {
		after.FailureThreshold = *patch.FailureThreshold
		overrides.FailureThreshold = patch.FailureThreshold
	}
	if after != before {
		if _, err := tx.Exec(ctx, "UPDATE monitor_settings SET interval_ns=$1, failure_threshold=$2 WHERE id=1",
			overrides.Interval, overrides.FailureThreshold); err != nil {
			return monitoring.Settings{}, err
		}
		fields := func(settings monitoring.Settings) auditDetail {
			return auditDetail{"intervaloMonitoreo": settings.Interval.String(), "umbralFallosAlerta": settings.FailureThreshold}
		}
		if err := appendAudit(ctx, tx, "configuracion", "editar", 1, auditDetail{"cambios": diffAuditFields(fields(before), fields(after))}); err != nil {
			return monitoring.Settings{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return monitoring.Settings{}, err
	}

	s.state.Lock()
	defer s.state.Unlock()
	if s.current != after {
		s.current = after
		close(s.changed)
		s.changed = make(chan struct{})
	}
	return after, nil
}
