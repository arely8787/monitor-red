package http

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/dashboard"
)

type dashboardFixture struct {
	starts []time.Time
	end    time.Time
}

func (f *dashboardFixture) Snapshot(_ context.Context, starts []time.Time, end time.Time) (dashboard.Snapshot, error) {
	f.starts, f.end = starts, end
	var devices dashboard.Devices
	devices.Count("online", 2)
	buckets := make([]dashboard.Bucket, len(starts))
	buckets[len(buckets)-1] = dashboard.Bucket{Available: 1, Measured: 2}
	return dashboard.Snapshot{Devices: devices, OpenAlerts: 1, Buckets: buckets}, nil
}

func TestDashboardRoute(t *testing.T) {
	adminToken, readerToken := strings.Repeat("C", 43), strings.Repeat("D", 43)
	users := &memoryUsers{next: 3, items: map[int64]auth.User{
		1: {ID: 1, Role: auth.Admin, Active: true},
		2: {ID: 2, Role: auth.Reader, Active: true},
	}}
	sessions := &memorySessions{items: map[string]auth.Session{adminToken: {UserID: 1, Role: auth.Admin}, readerToken: {UserID: 2, Role: auth.Reader}}}
	authentication := &Authentication{Users: users, Sessions: sessions, TTL: time.Hour}
	fixture := &dashboardFixture{}
	now := time.Date(2026, 12, 3, 5, 30, 0, 0, time.UTC)
	app := newApp([]string{"http://localhost:3000"}, func(context.Context) error { return nil })
	app.Get("/api/dashboard", authentication.require, dashboardHandler{repository: fixture, now: func() time.Time { return now }}.summary)

	get := func(path, token string) (int, map[string]any) {
		t.Helper()
		request := httptest.NewRequest("GET", path, nil)
		if token != "" {
			request.Header.Set("Cookie", sessionCookie+"="+token)
		}
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var body map[string]any
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, body
	}

	if status, body := get("/api/dashboard", ""); status != 401 || body["message"] != "inicia sesión para continuar" {
		t.Fatalf("sin sesión: %d %v", status, body)
	}
	if status, body := get("/api/dashboard?periodo=anio", readerToken); status != 400 || body["message"] != "periodo debe ser dia, semana o mes" {
		t.Fatalf("periodo inválido: %d %v", status, body)
	}
	for _, token := range []string{adminToken, readerToken} {
		status, body := get("/api/dashboard", token)
		if status != 200 || body["periodo"] != "dia" || body["alertasAbiertas"] != float64(1) {
			t.Fatalf("periodo por defecto: %d %v", status, body)
		}
	}
	status, body := get("/api/dashboard?periodo=mes", readerToken)
	if status != 200 || body["periodo"] != "mes" || body["intervaloSegundos"] != float64(86400) {
		t.Fatalf("mes: %d %v", status, body)
	}
	if len(fixture.starts) != 30 || !fixture.end.Equal(time.Date(2026, 12, 3, 6, 0, 0, 0, time.UTC)) {
		t.Fatalf("ventana enviada al repositorio: %d puntos, fin %s", len(fixture.starts), fixture.end)
	}
	serie := body["serie"].([]any)
	last := serie[len(serie)-1].(map[string]any)
	if body["hasta"] != "2026-12-03T06:00:00Z" || last["t"] != "2026-12-02T06:00:00Z" || last["valor"] != float64(50) || last["muestras"] != float64(2) {
		t.Fatalf("último punto = %v, hasta = %v", last, body["hasta"])
	}
	if first := serie[0].(map[string]any); first["valor"] != nil {
		t.Fatalf("un intervalo vacío debe ser null: %v", first)
	}
}
