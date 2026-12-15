package storage

import (
	"io/fs"
	"testing"

	"monitor-red/backend/internal/monitoring"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Las migraciones 00018 (severidades, sin perder alertas) y 00019 (interfaz
// de la alerta) se pueden revertir y volver a aplicar.
func TestAlertLevelsMigrationUpDownUp(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	db := stdlib.OpenDB(*pool.Config().ConnConfig)
	defer db.Close()
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 17); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO alerts(id,dispositivo,tipo,severidad,estado) VALUES
		(1,'R1','caida_disponibilidad','critica','abierta'),
		(2,'R2','otro_tipo','advertencia','resuelta'),
		(3,'R3','otro_tipo','info','abierta')`); err != nil {
		t.Fatal(err)
	}
	severities := func() map[int64]string {
		t.Helper()
		rows, err := pool.Query(ctx, "SELECT id,severidad FROM alerts ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		got := make(map[int64]string)
		var id int64
		var severity string
		if _, err := pgx.ForEachRow(rows, []any{&id, &severity}, func() error {
			got[id] = severity
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	assertSeverities := func(step string, want map[int64]string) {
		t.Helper()
		got := severities()
		if len(got) != len(want) {
			t.Fatalf("%s: se perdieron alertas: %v", step, got)
		}
		for id, severity := range want {
			if got[id] != severity {
				t.Fatalf("%s: alerta %d con severidad %q, se esperaba %q", step, id, got[id], severity)
			}
		}
	}
	newLevels := map[int64]string{1: "critico", 2: "medio", 3: "bajo"}
	oldLevels := map[int64]string{1: "critica", 2: "advertencia", 3: "info"}

	for round := range 2 {
		if _, err := provider.UpTo(ctx, 19); err != nil {
			t.Fatalf("Up (vuelta %d): %v", round, err)
		}
		assertSeverities("Up", newLevels)
		var hasInterface bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM information_schema.columns
			WHERE table_name='alerts' AND column_name='interfaz')`).Scan(&hasInterface); err != nil || !hasInterface {
			t.Fatalf("Up debía agregar alerts.interfaz (00019): %t, %v", hasInterface, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO alerts(dispositivo,tipo,severidad) VALUES ('R9','x','critica')`); err == nil {
			t.Fatal("después de Up no se debe aceptar la severidad vieja")
		}
		store := &MonitorSettingsStore{pool: pool}
		thresholds, err := store.Thresholds(ctx)
		if err != nil || thresholds != monitoring.DefaultAlertThresholds {
			t.Fatalf("umbrales por defecto inesperados: %+v, %v", thresholds, err)
		}

		if _, err := provider.DownTo(ctx, 17); err != nil {
			t.Fatalf("Down (vuelta %d): %v", round, err)
		}
		assertSeverities("Down", oldLevels)
		if _, err := pool.Exec(ctx, `INSERT INTO alerts(dispositivo,tipo,severidad) VALUES ('R9','x','medio')`); err == nil {
			t.Fatal("después de Down no se debe aceptar la severidad nueva")
		}
		var columns int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
			WHERE table_name='monitor_settings' AND column_name LIKE ANY (ARRAY['umbral_%_pct','muestras_%','margen_%'])`).Scan(&columns); err != nil || columns != 0 {
			t.Fatalf("Down debía quitar las columnas de umbrales: %d, %v", columns, err)
		}
	}
}
