package storage

import (
	"context"
	"sync"
	"testing"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/notifications"

	"github.com/jackc/pgx/v5/pgxpool"
)

type usageAlertRow struct {
	ID       int64
	Type     string
	Level    string
	State    string
	Ticket   *string // prioridad del ticket automático
	Resolver *string
}

func usageAlerts(t *testing.T, pool *pgxpool.Pool) []usageAlertRow {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT a.id,a.tipo,a.severidad,a.estado,t.prioridad,a.resolution_source
FROM alerts a LEFT JOIN tickets t ON t.alert_id=a.id WHERE a.tipo<>$1 ORDER BY a.id`, alerts.AvailabilityOutage)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var list []usageAlertRow
	for rows.Next() {
		var r usageAlertRow
		if err := rows.Scan(&r.ID, &r.Type, &r.Level, &r.State, &r.Ticket, &r.Resolver); err != nil {
			t.Fatal(err)
		}
		list = append(list, r)
	}
	return list
}

func openUsage(t *testing.T, pool *pgxpool.Pool) map[string]bool {
	t.Helper()
	open := make(map[string]bool)
	for _, a := range usageAlerts(t, pool) {
		if a.State == "abierta" {
			open[a.Type] = true
		}
	}
	return open
}

func assertOpen(t *testing.T, pool *pgxpool.Pool, step string, want ...string) {
	t.Helper()
	got := openUsage(t, pool)
	if len(got) != len(want) {
		t.Fatalf("%s: abiertas %v, se esperaban %v", step, got, want)
	}
	for _, kind := range want {
		if !got[kind] {
			t.Fatalf("%s: abiertas %v, se esperaban %v", step, got, want)
		}
	}
}

// Muestras de ejemplo: abre al cruzar el umbral las N veces seguidas, no
// duplica, ignora los huecos, no se resuelve dentro del margen y se resuelve
// tras las muestras de resolución por debajo de umbral − margen.
func TestUsageAlertsOpenAndResolveWithHysteresis(t *testing.T) {
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "3")
	pool := testDatabase(t)
	seedUsers(t, pool)
	ctx := context.Background()
	var target devices.ProbeTarget
	if err := pool.QueryRow(ctx, `INSERT INTO devices(nombre,ip,tipo,metodo) VALUES('R1','192.0.2.1','router','restconf')
RETURNING id,updated_at`).Scan(&target.DeviceID, &target.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	store := NewDeviceStore(pool, nil)
	at := target.UpdatedAt
	record := func(cpu *int, memory *float64) {
		t.Helper()
		at = at.Add(15 * time.Second)
		ok, code := true, "ok"
		sample := monitoring.AvailabilitySample{DeviceID: target.DeviceID, SampledAt: at, Available: &ok, DiagnosticCode: &code, CPU: cpu}
		if memory != nil {
			sample.Memory = &monitoring.Memory{Percent: *memory}
		}
		if err := store.RecordAvailability(ctx, target, sample, "online", 3); err != nil {
			t.Fatal(err)
		}
	}
	cpu := func(values ...int) {
		t.Helper()
		for _, v := range values {
			record(&v, nil)
		}
	}
	gap := func() { t.Helper(); record(nil, nil) }

	// Nivel bajo: dos muestras no bastan, la tercera abre y no se duplica.
	cpu(85, 85)
	assertOpen(t, pool, "antes de 3 muestras")
	gap() // el hueco no rompe ni suma a la racha
	cpu(85)
	assertOpen(t, pool, "tercera muestra", alerts.CPUHigh)
	cpu(90, 88)
	if n := len(usageAlerts(t, pool)); n != 1 {
		t.Fatalf("no debe duplicar la alerta: %d", n)
	}
	inbox := inboxOf(t, pool)
	if len(inbox) != 2 || inbox[0].userID != 1 || inbox[1].userID != 2 {
		t.Fatalf("aviso a cada usuario activo: %+v", inbox)
	}
	if e := inbox[0]; e.kind != notifications.AlertOpened || e.title != "Alerta de nivel bajo: R1" ||
		e.msg != "La CPU está al 85 % (umbral 80 %, 3 muestras seguidas)." || e.ticketID != nil {
		t.Fatalf("aviso de nivel bajo (sin ticket): %+v", e)
	}

	// Nivel medio: abre su propia alerta, con ticket de prioridad Media.
	cpu(96, 97)
	assertOpen(t, pool, "dos muestras muy altas", alerts.CPUHigh)
	cpu(99)
	assertOpen(t, pool, "tres muestras muy altas", alerts.CPUHigh, alerts.CPUVeryHigh)
	medium := usageAlerts(t, pool)[1]
	if medium.Level != alerts.LevelMedium || medium.Ticket == nil || *medium.Ticket != "Media" {
		t.Fatalf("alerta de nivel medio con ticket Media: %+v", medium)
	}
	if low := usageAlerts(t, pool)[0]; low.Level != alerts.LevelLow || low.Ticket != nil {
		t.Fatalf("el nivel bajo no abre ticket: %+v", low)
	}
	if e := inboxOf(t, pool)[2]; e.title != "Alerta de nivel medio: R1" ||
		e.msg != "La CPU está al 99 % (umbral 95 %, 3 muestras seguidas). Se abrió el ticket #1." {
		t.Fatalf("aviso de nivel medio: %+v", e)
	}

	// Histéresis del nivel medio (resuelve bajo 90 % en 2 muestras seguidas).
	cpu(92, 91, 90)
	assertOpen(t, pool, "dentro del margen", alerts.CPUHigh, alerts.CPUVeryHigh)
	cpu(89, 93, 89)
	assertOpen(t, pool, "muestras bajo el margen no seguidas", alerts.CPUHigh, alerts.CPUVeryHigh)
	gap()
	cpu(85)
	assertOpen(t, pool, "dos seguidas con un hueco entre ellas", alerts.CPUHigh)
	resolved := inboxOf(t, pool)[4:]
	if len(resolved) != 2 || resolved[0].kind != notifications.AlertResolved ||
		resolved[0].title != "Alerta resuelta: R1" || resolved[0].msg != "El uso de CPU volvió a la normalidad." {
		t.Fatalf("aviso de resolución: %+v", resolved)
	}

	// Nivel bajo: entre 75 y 80 % sigue abierta; bajo 75 % dos veces se resuelve.
	cpu(79, 76, 75, 75)
	assertOpen(t, pool, "75 % no está por debajo de 75 %", alerts.CPUHigh)
	cpu(74)
	assertOpen(t, pool, "una sola muestra bajo el margen", alerts.CPUHigh)
	cpu(60)
	assertOpen(t, pool, "resuelta")
	for _, a := range usageAlerts(t, pool) {
		if a.State != "resuelta" || a.Resolver == nil || *a.Resolver != alerts.ResolvedAutomatically {
			t.Fatalf("resolución automática: %+v", a)
		}
	}

	// Vuelve a abrir solo con N muestras nuevas; la memoria es independiente.
	cpu(81, 81)
	memory := 96.4
	for range 3 {
		record(nil, &memory)
	}
	assertOpen(t, pool, "memoria muy alta", alerts.MemoryHigh, alerts.MemoryVeryHigh)
	if e := inboxOf(t, pool); e[len(e)-1].msg != "La memoria está al 96 % (umbral 95 %, 3 muestras seguidas). Se abrió el ticket #2." {
		t.Fatalf("aviso de memoria: %+v", e[len(e)-1])
	}

	// Los umbrales se leen de la base en cada muestra (otra réplica pudo cambiarlos).
	if _, err := pool.Exec(ctx, `UPDATE monitor_settings SET muestras_umbral=1 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	cpu(82)
	assertOpen(t, pool, "umbral leído de la base", alerts.CPUHigh, alerts.MemoryHigh, alerts.MemoryVeryHigh)
}

// Dos réplicas guardan a la vez la muestra que cruza el umbral: el candado
// del equipo deja una sola alerta abierta.
func TestUsageAlertsConcurrentSamplesOpenOnce(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE monitor_settings SET muestras_umbral=1 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	var target devices.ProbeTarget
	if err := pool.QueryRow(ctx, `INSERT INTO devices(nombre,ip,tipo,metodo) VALUES('R1','192.0.2.1','router','restconf')
RETURNING id,updated_at`).Scan(&target.DeviceID, &target.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	store := NewDeviceStore(pool, nil)
	for round := range 5 {
		start := make(chan struct{})
		var writers sync.WaitGroup
		for i := range 2 {
			writers.Go(func() {
				<-start
				ok, code, value := true, "ok", 99
				at := target.UpdatedAt.Add(time.Duration(round*10+i+1) * time.Second)
				sample := monitoring.AvailabilitySample{DeviceID: target.DeviceID, SampledAt: at, Available: &ok, DiagnosticCode: &code, CPU: &value}
				if err := store.RecordAvailability(ctx, target, sample, "online", 3); err != nil {
					t.Error(err)
				}
			})
		}
		close(start)
		writers.Wait()
		var samples, open int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM metric_samples`).Scan(&samples); err != nil || samples != 2*(round+1) {
			t.Fatalf("vuelta %d: las dos muestras se guardan: %d, %v", round, samples, err)
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE estado='abierta' AND tipo=ANY($1)`, alerts.UsageTypes()).Scan(&open); err != nil || open != 2 {
			t.Fatalf("vuelta %d: se esperaban 2 alertas abiertas (alta y muy alta), hay %d, %v", round, open, err)
		}
	}
}
