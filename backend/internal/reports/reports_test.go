package reports

import (
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/alerts"
)

var base = time.Date(2026, 12, 3, 18, 0, 0, 0, time.UTC)

func at(d time.Duration) time.Time { return base.Add(d) }
func ptr[T any](v T) *T            { return &v }

func outage(id int64, device *int64, name string, start time.Time, resolved *time.Time) alerts.Alert {
	state := "abierta"
	if resolved != nil {
		state = "resuelta"
	}
	return alerts.Alert{ID: id, DeviceID: device, Device: name, Type: alerts.AvailabilityOutage, Severity: "critica", State: state, StartedAt: start, ResolvedAt: resolved}
}

func TestIncidentsClipToRangeAndCutOpenAlerts(t *testing.T) {
	from, until := at(-24*time.Hour), base
	list := []alerts.Alert{
		// Cerrada, dentro del rango: 30 min.
		outage(1, ptr[int64](4), "R1", at(-2*time.Hour), ptr(at(-90*time.Minute))),
		// Empezó antes de desde y siguió dentro: solo cuenta desde desde (1 h).
		outage(2, ptr[int64](4), "R1", at(-26*time.Hour), ptr(at(-23*time.Hour))),
		// Abierta: termina en el corte (10 min).
		outage(3, ptr[int64](5), "R2", at(-10*time.Minute), nil),
		// Se resolvió después de hasta (hasta en el pasado): se recorta al corte.
		outage(4, ptr[int64](5), "R2", at(-5*time.Minute), ptr(at(time.Hour))),
		// Terminó antes de desde: fuera.
		outage(5, ptr[int64](4), "R1", at(-30*time.Hour), ptr(at(-25*time.Hour))),
		// Empezó después del corte: fuera.
		outage(6, ptr[int64](4), "R1", at(time.Minute), nil),
		// Otro tipo de alerta: fuera.
		{ID: 7, Type: "otro", Device: "R1", StartedAt: at(-time.Hour)},
	}
	got := Incidents(list, from, until)
	want := map[int64]int64{4: 5 * 60_000, 3: 10 * 60_000, 1: 30 * 60_000, 2: 60 * 60_000}
	order := []int64{4, 3, 1, 2}
	if len(got) != len(order) {
		t.Fatalf("incidentes = %+v", got)
	}
	for i, item := range got {
		if item.ID != order[i] || item.MsInRange != want[item.ID] {
			t.Fatalf("posición %d: id %d, ms %d", i, item.ID, item.MsInRange)
		}
	}
}

func TestIncidentsInclusiveBoundsAndMilliseconds(t *testing.T) {
	from, until := at(-time.Hour), base
	list := []alerts.Alert{
		// Se resolvió exactamente en desde: entra con 0.
		outage(1, nil, "viejo", at(-2*time.Hour), ptr(from)),
		// Empezó exactamente en el corte: entra con 0.
		outage(2, ptr[int64](1), "R1", until, nil),
		// Se resolvió 0.9 ms antes de desde: al truncar a ms queda 1 ms antes, fuera.
		outage(3, ptr[int64](1), "R1", at(-3*time.Hour), ptr(from.Add(-900*time.Microsecond))),
		// Empezó 0.9 ms después del corte: truncado es igual al corte, entra.
		outage(4, ptr[int64](1), "R1", until.Add(900*time.Microsecond), nil),
		// Los microsegundos se descartan antes de restar: 1999.9 ms -> 1999 ms.
		outage(5, ptr[int64](1), "R1", at(-30*time.Minute).Add(100*time.Microsecond), ptr(at(-30*time.Minute).Add(1999*time.Millisecond+999*time.Microsecond))),
	}
	got := Incidents(list, from, until)
	ms := map[int64]int64{}
	for _, item := range got {
		ms[item.ID] = item.MsInRange
	}
	if len(got) != 4 || ms[1] != 0 || ms[2] != 0 || ms[4] != 0 || ms[5] != 1999 {
		t.Fatalf("incidentes = %v", ms)
	}
	if _, ok := ms[3]; ok {
		t.Fatal("la alerta resuelta antes de desde no debe entrar")
	}
}

func TestIncidentsOrderTiesByID(t *testing.T) {
	start := at(-time.Hour)
	got := Incidents([]alerts.Alert{
		outage(1, nil, "a", start, nil),
		outage(3, nil, "a", start.Add(500*time.Microsecond), nil), // mismo milisegundo
		outage(2, nil, "a", start, nil),
	}, at(-2*time.Hour), base)
	if got[0].ID != 3 || got[1].ID != 2 || got[2].ID != 1 {
		t.Fatalf("orden = %d %d %d", got[0].ID, got[1].ID, got[2].ID)
	}
}

func TestSummarize(t *testing.T) {
	from, until := at(-24*time.Hour), base
	items := Incidents([]alerts.Alert{
		outage(10, ptr[int64](4), "R1", at(-3*time.Hour), ptr(at(-2*time.Hour))), // 1 h
		outage(11, ptr[int64](5), "R2", at(-6*time.Hour), ptr(at(-5*time.Hour))), // 1 h
		outage(12, ptr[int64](4), "R1", at(-8*time.Hour), ptr(at(-7*time.Hour))), // 1 h
		outage(13, nil, "borrado", at(-9*time.Hour), ptr(at(-7*time.Hour))),      // 2 h
		outage(14, nil, "borrado", at(-12*time.Hour), ptr(at(-12*time.Hour))),    // 0
		outage(15, ptr[int64](6), "R3", at(-4*time.Hour), ptr(at(-3*time.Hour))), // 1 h
		outage(16, nil, "otro borrado", at(-5*time.Hour), ptr(at(-3*time.Hour))), // 2 h
	}, from, until)
	summary, rows := Summarize(items)
	if summary.Incidents != 7 || summary.AffectedDevices != 5 || summary.MsTotal != 8*3_600_000 {
		t.Fatalf("resumen = %+v", summary)
	}
	// Empate en 2 h entre 13 y 16: gana el de inicio más reciente (16).
	if summary.Longest == nil || summary.Longest.AlertID != 16 || summary.Longest.Ms != 2*3_600_000 || summary.Longest.DeviceID != nil {
		t.Fatalf("más largo = %+v", summary.Longest)
	}
	// R1 suma 2 h; "borrado" 2 h; "otro borrado" 2 h; R3 y R2 1 h.
	// Empates: orden de aparición (inicio más reciente primero).
	names := []string{}
	for _, row := range rows {
		names = append(names, row.Device)
	}
	if strings.Join(names, ",") != "R1,otro borrado,borrado,R3,R2" {
		t.Fatalf("por equipo = %v", names)
	}
	r1 := rows[0]
	if *r1.DeviceID != 4 || r1.Incidents != 2 || r1.MsMax != 3_600_000 || !r1.LastStarted.Equal(at(-3*time.Hour)) {
		t.Fatalf("R1 = %+v", r1)
	}
	if rows[2].Incidents != 2 || rows[2].DeviceID != nil {
		t.Fatalf("equipo eliminado = %+v", rows[2])
	}
}

func TestSummarizeEmpty(t *testing.T) {
	summary, rows := Summarize(nil)
	if summary.Incidents != 0 || summary.MsTotal != 0 || summary.Longest != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("vacío = %+v %v", summary, rows)
	}
}

func TestPageUsesStartAndID(t *testing.T) {
	start := at(-time.Hour)
	items := Incidents([]alerts.Alert{
		outage(1, nil, "a", at(-3*time.Hour), nil),
		outage(5, nil, "a", start, nil),
		outage(4, nil, "a", start, nil),
		outage(9, nil, "a", at(-2*time.Hour), nil), // ID mayor pero inicio anterior
		outage(2, nil, "a", at(-30*time.Minute), nil),
	}, at(-4*time.Hour), base)
	// Orden: 2, 5, 4, 9, 1.
	var seen []int64
	var cursor *int64
	var cursorStart *time.Time
	for pages := 0; pages < 10; pages++ {
		page, next := Page(items, cursor, cursorStart, 2)
		for _, item := range page {
			seen = append(seen, item.ID)
		}
		if next == nil {
			break
		}
		for _, item := range items {
			if item.ID == *next {
				cursorStart = ptr(item.StartedAt)
			}
		}
		cursor = next
	}
	if len(seen) != 5 || seen[0] != 2 || seen[1] != 5 || seen[2] != 4 || seen[3] != 9 || seen[4] != 1 {
		t.Fatalf("páginas = %v", seen)
	}
	// Un cursor que ya no está en la lista sigue funcionando por su inicio e ID.
	// (inicio, 3) va después de 5 y 4 por el empate de ID.
	page, next := Page(items, ptr[int64](3), ptr(start), 10)
	if next != nil || len(page) != 2 || page[0].ID != 9 {
		t.Fatalf("cursor ausente = %+v", page)
	}
	page, next = Page(items, ptr[int64](7), ptr(start), 10)
	if next != nil || len(page) != 4 || page[0].ID != 5 {
		t.Fatalf("cursor ausente con empate = %+v", page)
	}
}

func TestBuild(t *testing.T) {
	query := Query{From: at(-time.Hour), Until: base}
	report := Build(query, Data{Alerts: []alerts.Alert{
		outage(1, nil, "a", at(-30*time.Minute), nil),
		outage(2, nil, "b", at(-20*time.Minute), nil),
	}}, 1)
	if len(report.Items) != 1 || report.Items[0].ID != 2 || report.NextCursor == nil || *report.NextCursor != 2 ||
		report.Summary.Incidents != 2 || len(report.ByDevice) != 2 || !report.From.Equal(query.From) || !report.Until.Equal(base) {
		t.Fatalf("reporte = %+v", report)
	}
}

func TestRoundSeconds(t *testing.T) {
	for ms, want := range map[int64]int64{0: 0, 499: 0, 500: 1, 1499: 1, 1500: 2, 2500: 3, 3_600_000: 3600} {
		if got := RoundSeconds(ms); got != want {
			t.Fatalf("RoundSeconds(%d) = %d, quería %d", ms, got, want)
		}
	}
}

func TestCSV(t *testing.T) {
	items := Incidents([]alerts.Alert{
		outage(7, nil, `=HYPERLINK("x")`, at(-90*time.Minute), ptr(at(-89*time.Minute).Add(-500*time.Millisecond))),
		outage(8, ptr[int64](4), "Router, \"núcleo\"", at(-30*time.Minute).Add(250*time.Millisecond), nil),
		outage(9, ptr[int64](5), "-R3", at(-20*time.Minute), nil),
		outage(10, ptr[int64](6), "+R4", at(-15*time.Minute), nil),
		outage(11, ptr[int64](7), "@R5", at(-10*time.Minute), nil),
	}, at(-2*time.Hour), base)
	got := string(CSV(items))
	want := "\uFEFF" + strings.Join([]string{
		`"alerta_id","equipo","equipo_id","tipo","severidad","estado","inicio_utc","fin_utc","segundos_en_rango"`,
		`"11","'@R5","7","caida_disponibilidad","critica","abierta","2026-12-03T17:50:00Z","","600"`,
		`"10","'+R4","6","caida_disponibilidad","critica","abierta","2026-12-03T17:45:00Z","","900"`,
		`"9","'-R3","5","caida_disponibilidad","critica","abierta","2026-12-03T17:40:00Z","","1200"`,
		`"8","Router, ""núcleo""","4","caida_disponibilidad","critica","abierta","2026-12-03T17:30:00.25Z","","1800"`,
		`"7","'=HYPERLINK(""x"")","","caida_disponibilidad","critica","resuelta","2026-12-03T16:30:00Z","2026-12-03T16:30:59.5Z","60"`,
	}, "\r\n")
	if got != want {
		t.Fatalf("CSV:\n%q\nquería:\n%q", got, want)
	}
	// 1799.75 s se redondea a 1800; 59.5 s a 60 (0.5 hacia arriba).
	if empty := string(CSV(nil)); empty != "\uFEFF"+`"alerta_id","equipo","equipo_id","tipo","severidad","estado","inicio_utc","fin_utc","segundos_en_rango"` {
		t.Fatalf("CSV vacío = %q", empty)
	}
}

func TestFilename(t *testing.T) {
	from := time.Date(2026, 11, 26, 23, 30, 0, 0, time.FixedZone("CST", -6*3600))
	if got := Filename(from, base); got != "incidentes-2026-11-27-a-2026-12-03.csv" {
		t.Fatalf("nombre = %s", got)
	}
}
