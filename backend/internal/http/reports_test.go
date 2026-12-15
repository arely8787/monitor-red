package http

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/reports"
)

type reportFixture struct {
	calls int
	query reports.Query
	data  reports.Data
	err   error
}

func (f *reportFixture) Load(_ context.Context, query reports.Query) (reports.Data, error) {
	f.calls++
	f.query = query
	return f.data, f.err
}

func TestReportRoute(t *testing.T) {
	adminToken, readerToken := strings.Repeat("E", 43), strings.Repeat("F", 43)
	users := &memoryUsers{next: 3, items: map[int64]auth.User{
		1: {ID: 1, Role: auth.Admin, Active: true},
		2: {ID: 2, Role: auth.Reader, Active: true},
	}}
	sessions := &memorySessions{items: map[string]auth.Session{adminToken: {UserID: 1, Role: auth.Admin}, readerToken: {UserID: 2, Role: auth.Reader}}}
	authentication := &Authentication{Users: users, Sessions: sessions, TTL: time.Hour}
	// La hora de la petición trae microsegundos: el corte se trunca a ms.
	now := time.Date(2026, 12, 3, 18, 0, 0, 123_456_000, time.UTC)
	cut := time.Date(2026, 12, 3, 18, 0, 0, 123_000_000, time.UTC)
	device := int64(4)
	resolved := cut.Add(-30 * time.Minute)
	fixture := &reportFixture{data: reports.Data{Alerts: []alerts.Alert{
		{ID: 9, DeviceID: &device, Device: "R1", Type: alerts.AvailabilityOutage, Severity: "critico", State: "abierta", StartedAt: cut.Add(-10 * time.Minute)},
		{ID: 8, DeviceID: &device, Device: "R1", Type: alerts.AvailabilityOutage, Severity: "critico", State: "resuelta", StartedAt: cut.Add(-time.Hour), ResolvedAt: &resolved},
	}}}
	calls := 0
	clock := func() time.Time { calls++; return now }
	app := newApp([]string{"http://localhost:3000"}, func(context.Context) error { return nil })
	app.Get("/api/reportes", authentication.require, reportHandler{repository: fixture, now: clock}.get)

	request := func(path, token string) (int, string, map[string]string) {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		if token != "" {
			req.Header.Set("Cookie", sessionCookie+"="+token)
		}
		response, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return response.StatusCode, string(body), map[string]string{
			"type":        response.Header.Get("Content-Type"),
			"disposition": response.Header.Get("Content-Disposition"),
		}
	}
	decode := func(body string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		return out
	}

	if status, body, _ := request("/api/reportes", ""); status != 401 || decode(body)["message"] != "inicia sesión para continuar" {
		t.Fatalf("sin sesión: %d %s", status, body)
	}

	// Valores por defecto: hasta = ahora (truncado), desde = 7 días antes.
	for _, token := range []string{adminToken, readerToken} {
		status, body, _ := request("/api/reportes", token)
		if status != 200 {
			t.Fatalf("por defecto: %d %s", status, body)
		}
		report := decode(body)
		if report["hasta"] != "2026-12-03T18:00:00.123Z" || report["desde"] != "2026-11-26T18:00:00.123Z" {
			t.Fatalf("rango por defecto: %v %v", report["desde"], report["hasta"])
		}
		if !fixture.query.Until.Equal(cut) || !fixture.query.From.Equal(cut.Add(-reports.DefaultRange)) || fixture.query.DeviceID != nil || fixture.query.Cursor != nil {
			t.Fatalf("consulta: %+v", fixture.query)
		}
		resumen := report["resumen"].(map[string]any)
		if resumen["incidentes"] != float64(2) || resumen["msTotal"] != float64(40*60_000) {
			t.Fatalf("resumen: %v", resumen)
		}
		items := report["items"].([]any)
		first := items[0].(map[string]any)
		if len(items) != 2 || first["id"] != float64(9) || first["msEnRango"] != float64(600_000) || first["inicio"] != "2026-12-03T17:50:00.123Z" || first["resolvedAt"] != nil {
			t.Fatalf("items: %v", items)
		}
		if report["nextCursor"] != nil {
			t.Fatalf("nextCursor: %v", report["nextCursor"])
		}
	}
	if calls != 2 {
		t.Fatalf("la hora actual se leyó %d veces en 2 peticiones", calls)
	}

	// hasta en el futuro se recorta al corte; filtros y paginación llegan al repositorio.
	status, body, _ := request("/api/reportes?desde=2026-12-03T17:00:00Z&hasta=2027-01-01T00:00:00Z&deviceId=4&limit=1&cursor=12", readerToken)
	if status != 200 {
		t.Fatalf("con filtros: %d %s", status, body)
	}
	report := decode(body)
	if report["hasta"] != "2026-12-03T18:00:00.123Z" || fixture.query.DeviceID == nil || *fixture.query.DeviceID != 4 ||
		fixture.query.Cursor == nil || *fixture.query.Cursor != 12 {
		t.Fatalf("filtros: %v %+v", report["hasta"], fixture.query)
	}

	// hasta en el pasado se respeta y fija el corte de las abiertas.
	if status, body, _ := request("/api/reportes?desde=2026-12-03T17:00:00Z&hasta=2026-12-03T17:55:00.5009Z&limit=1", readerToken); status != 200 {
		t.Fatalf("hasta pasado: %d %s", status, body)
	} else {
		report := decode(body)
		items := report["items"].([]any)
		if report["hasta"] != "2026-12-03T17:55:00.5Z" || len(items) != 1 || items[0].(map[string]any)["msEnRango"] != float64(5*60_000-123+500) ||
			report["nextCursor"] != float64(9) {
			t.Fatalf("hasta pasado: %s", body)
		}
	}

	errorsByPath := map[string]string{
		"/api/reportes?desde=ayer":                                                "desde debe ser una fecha RFC3339",
		"/api/reportes?hasta=2026-13-01T00:00:00Z":                                "hasta debe ser una fecha RFC3339",
		"/api/reportes?desde=2026-12-03T19:00:00Z":                                "desde debe ser anterior a hasta",
		"/api/reportes?desde=2026-12-03T12:00:00Z&hasta=2026-12-03T12:00:00Z":     "desde debe ser anterior a hasta",
		"/api/reportes?desde=2026-09-01T00:00:00Z":                                "el rango no puede pasar de 92 días",
		"/api/reportes?desde=2026-09-01T00:00:00Z&hasta=2026-12-02T00:00:00.001Z": "el rango no puede pasar de 92 días",
		"/api/reportes?deviceId=0":                                                "deviceId debe ser un entero positivo",
		"/api/reportes?formato=pdf":                                               "formato debe ser json o csv",
		"/api/reportes?limit=101":                                                 "limit debe estar entre 1 y 100",
		"/api/reportes?limit=0":                                                   "limit debe estar entre 1 y 100",
		"/api/reportes?cursor=abc":                                                "cursor debe ser un entero positivo",
	}
	for path, message := range errorsByPath {
		if status, body, _ := request(path, readerToken); status != 400 || decode(body)["message"] != message {
			t.Fatalf("%s: %d %s", path, status, body)
		}
	}
	// Exactamente 92 días es válido.
	if status, body, _ := request("/api/reportes?desde=2026-09-01T00:00:00Z&hasta=2026-12-02T00:00:00Z", readerToken); status != 200 {
		t.Fatalf("92 días: %d %s", status, body)
	}

	// CSV: ignora limit y cursor, trae todo el rango con BOM y nombre de archivo.
	before := fixture.calls
	status, body, headers := request("/api/reportes?formato=csv&desde=2026-12-03T17:00:00Z&limit=999&cursor=x", adminToken)
	if status != 200 || fixture.calls != before+1 || fixture.query.Cursor != nil {
		t.Fatalf("csv: %d %s %+v", status, body, fixture.query)
	}
	if headers["type"] != "text/csv; charset=utf-8" || headers["disposition"] != `attachment; filename="incidentes-2026-12-03-a-2026-12-03.csv"` {
		t.Fatalf("cabeceras csv: %v", headers)
	}
	lines := strings.Split(body, "\r\n")
	if !strings.HasPrefix(body, "\uFEFF\"alerta_id\"") || len(lines) != 3 || strings.HasSuffix(body, "\r\n") ||
		lines[1] != `"9","R1","4","caida_disponibilidad","critico","abierta","2026-12-03T17:50:00.123Z","","600"` ||
		lines[2] != `"8","R1","4","caida_disponibilidad","critico","resuelta","2026-12-03T17:00:00.123Z","2026-12-03T17:30:00.123Z","1800"` {
		t.Fatalf("csv: %q", body)
	}

	// Un cursor que no existe es un 400.
	fixture.err = reports.ErrCursorNotFound
	if status, body, _ := request("/api/reportes?cursor=999", readerToken); status != 400 || decode(body)["message"] != "cursor inválido" {
		t.Fatalf("cursor inexistente: %d %s", status, body)
	}
}
