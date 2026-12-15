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

const thresholdColumns = "umbral_alto_pct, umbral_muy_alto_pct, muestras_umbral, margen_resolucion_pct, muestras_resolucion"

func thresholdTargets(t *monitoring.AlertThresholds) []any {
	return []any{&t.HighPercent, &t.VeryHighPercent, &t.SamplesToOpen, &t.ResolveMarginPercent, &t.SamplesToResolve}
}

func thresholdAuditFields(t monitoring.AlertThresholds) auditDetail {
	return auditDetail{
		"umbralAltoPct":       t.HighPercent,
		"umbralMuyAltoPct":    t.VeryHighPercent,
		"muestrasUmbral":      t.SamplesToOpen,
		"margenResolucionPct": t.ResolveMarginPercent,
		"muestrasResolucion":  t.SamplesToResolve,
	}
}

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

// Thresholds lee los umbrales de PostgreSQL, no de la memoria de la réplica:
// así un cambio hecho en app1 se ve igual desde app2.
func (s *MonitorSettingsStore) Thresholds(ctx context.Context) (monitoring.AlertThresholds, error) {
	var thresholds monitoring.AlertThresholds
	if err := s.pool.QueryRow(ctx, "SELECT "+thresholdColumns+" FROM monitor_settings WHERE id=1").Scan(thresholdTargets(&thresholds)...); err != nil {
		return monitoring.AlertThresholds{}, errors.New("no se pudieron cargar los umbrales de alertas")
	}
	return thresholds, nil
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
	var thresholdsBefore monitoring.AlertThresholds
	if err := tx.QueryRow(ctx, "SELECT interval_ns, failure_threshold, "+thresholdColumns+" FROM monitor_settings WHERE id=1 FOR UPDATE").
		Scan(append([]any{&overrides.Interval, &overrides.FailureThreshold}, thresholdTargets(&thresholdsBefore)...)...); err != nil {
		return monitoring.Settings{}, err
	}
	// Las reglas entre umbrales (alto < muy alto, margen < alto) dependen de
	// los valores actuales, por eso se validan con la fila bloqueada.
	thresholdsAfter := patch.Thresholds.Apply(thresholdsBefore)
	if err := thresholdsAfter.Validate(); err != nil {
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
	if after != before || thresholdsAfter != thresholdsBefore {
		t := thresholdsAfter
		if _, err := tx.Exec(ctx, `UPDATE monitor_settings SET interval_ns=$1, failure_threshold=$2,
  umbral_alto_pct=$3, umbral_muy_alto_pct=$4, muestras_umbral=$5, margen_resolucion_pct=$6, muestras_resolucion=$7
WHERE id=1`, overrides.Interval, overrides.FailureThreshold,
			t.HighPercent, t.VeryHighPercent, t.SamplesToOpen, t.ResolveMarginPercent, t.SamplesToResolve); err != nil {
			return monitoring.Settings{}, err
		}
		fields := func(settings monitoring.Settings, thresholds monitoring.AlertThresholds) auditDetail {
			detail := thresholdAuditFields(thresholds)
			detail["intervaloMonitoreo"] = settings.Interval.String()
			detail["umbralFallosAlerta"] = settings.FailureThreshold
			return detail
		}
		changes := diffAuditFields(fields(before, thresholdsBefore), fields(after, thresholdsAfter))
		if err := appendAudit(ctx, tx, "configuracion", "editar", 1, auditDetail{"cambios": changes}); err != nil {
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
