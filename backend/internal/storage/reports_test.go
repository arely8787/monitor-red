package storage

import (
	"context"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/reports"
)

func TestReportMigration(t *testing.T) {
	source, err := migrations.ReadFile("migrations/00014_index_alerts_by_start.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"-- +goose Up", "-- +goose Down",
		"CREATE INDEX alerts_tipo_inicio_idx ON alerts (tipo, inicio DESC, id DESC)",
		"DROP INDEX alerts_tipo_inicio_idx",
	} {
		if !strings.Contains(string(source), want) {
			t.Errorf("la migración 00014 debe contener %q", want)
		}
	}
}

func TestReportStoreLoad(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	var r1, r2 int64
	if err := pool.QueryRow(ctx, `INSERT INTO devices(nombre,ip,tipo,metodo) VALUES('R1','192.0.2.1','router','ping') RETURNING id`).Scan(&r1); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO devices(nombre,ip,tipo,metodo) VALUES('R2','192.0.2.2','router','ping') RETURNING id`).Scan(&r2); err != nil {
		t.Fatal(err)
	}
	until := time.Date(2026, 12, 3, 18, 0, 0, 0, time.UTC)
	from := until.Add(-24 * time.Hour)
	// IDs fijos: 1 a 8.
	_, err := pool.Exec(ctx, `
INSERT INTO alerts(id,device_id,dispositivo,tipo,severidad,estado,inicio,resolved_at) VALUES
 (1,$1,'R1','caida_disponibilidad','critica','resuelta',$3::timestamptz - interval '2 hours',$3::timestamptz - interval '1 hour'),
 (2,$1,'R1','caida_disponibilidad','critica','resuelta',$4::timestamptz - interval '1 hour',$4::timestamptz),
 (3,$1,'R1','caida_disponibilidad','critica','resuelta',$4::timestamptz - interval '1 hour',$4::timestamptz - interval '900 microseconds'),
 (4,$2,'R2','caida_disponibilidad','critica','abierta',$3::timestamptz + interval '900 microseconds',NULL),
 (5,$2,'R2','caida_disponibilidad','critica','abierta',$3::timestamptz + interval '1 millisecond',NULL),
 (6,$2,'R2','otro_tipo','advertencia','abierta',$3::timestamptz - interval '1 hour',NULL),
 (7,NULL,'Eliminado','caida_disponibilidad','critica','abierta',$4::timestamptz - interval '3 days',NULL),
 (8,$2,'R2','caida_disponibilidad','critica','resuelta',$3::timestamptz - interval '3 hours',$3::timestamptz + interval '1 hour')`,
		r1, r2, until, from)
	if err != nil {
		t.Fatal(err)
	}
	store := NewReportStore(pool)
	ids := func(data reports.Data) string {
		var out []string
		for _, alert := range data.Alerts {
			out = append(out, string(rune('0'+alert.ID)))
		}
		return strings.Join(out, ",")
	}

	data, err := store.Load(ctx, reports.Query{From: from, Until: until})
	if err != nil {
		t.Fatal(err)
	}
	// Fuera: 3 (resuelta 0.9 ms antes de desde), 5 (empieza 1 ms después del corte), 6 (otro tipo).
	// Dentro: 4 (mismo milisegundo que el corte), 2 (resuelta justo en desde), 7 (abierta desde antes).
	if got := ids(data); got != "4,1,8,2,7" {
		t.Fatalf("alertas = %s", got)
	}
	if data.CursorStart != nil {
		t.Fatal("sin cursor no hay inicio de cursor")
	}
	if !data.Alerts[0].StartedAt.Equal(until.Add(900*time.Microsecond)) || data.Alerts[0].StartedAt.Location() != time.UTC {
		t.Fatalf("inicio = %v", data.Alerts[0].StartedAt)
	}

	items := reports.Incidents(data.Alerts, from, until)
	if len(items) != 5 {
		t.Fatalf("incidentes = %d", len(items))
	}

	device := r1
	data, err = store.Load(ctx, reports.Query{From: from, Until: until, DeviceID: &device})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(data); got != "1,2" {
		t.Fatalf("filtro por equipo = %s", got)
	}

	cursor := int64(8)
	data, err = store.Load(ctx, reports.Query{From: from, Until: until, Cursor: &cursor})
	if err != nil {
		t.Fatal(err)
	}
	if data.CursorStart == nil || !data.CursorStart.Equal(until.Add(-3*time.Hour)) {
		t.Fatalf("inicio del cursor = %v", data.CursorStart)
	}
	missing := int64(99)
	if _, err := store.Load(ctx, reports.Query{From: from, Until: until, Cursor: &missing}); err != reports.ErrCursorNotFound {
		t.Fatalf("cursor inexistente: %v", err)
	}
}
