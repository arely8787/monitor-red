package storage

import (
	"bytes"
	"io"
	"io/fs"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/auth"
	api "monitor-red/backend/internal/http"
	"monitor-red/backend/internal/monitoring"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestMonitorSettingsRoutes(t *testing.T) {
	t.Setenv("MONITOR_ENABLED", "false")
	t.Setenv("MONITOR_INTERVAL", "60s")
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "3")
	pool := testDatabase(t)
	ctx := t.Context()
	store, err := NewMonitorSettingsStore(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	users := NewUserStore(pool)
	sessions := &auditSessions{items: make(map[string]auth.Session)}
	for _, role := range []string{auth.Admin, auth.Reader} {
		token := string(role)
		user, err := users.Create(ctx, auth.User{Email: token + "@example.test", Name: token, Roles: []string{role}}, "hash-de-prueba", false)
		if err != nil {
			t.Fatal(err)
		}
		sessions.items[token] = auth.Session{UserID: user.ID, Version: user.Version, Role: role}
	}
	authentication, err := api.NewAuthentication(users, sessions, time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	app := api.New(nil, "http://localhost:3000", pool.Ping, authentication, nil, nil, nil, nil, nil, nil, nil, nil, NewAuditStore(pool), store, nil)
	call := func(method, path, token, csrf, origin, contentType, body string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Origin", origin)
		req.Header.Set("X-CSRF-Protection", csrf)
		req.Header.Set("Cookie", "monitor_red_session="+token)
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s: se esperaba %d, respondió %d %s", method, path, status, res.StatusCode, data)
		}
		if status >= 400 && !bytes.Contains(data, []byte(`"message"`)) {
			t.Fatalf("error sin message: %s", data)
		}
		return data
	}
	const path = "/api/configuracion"
	const origin = "http://localhost:3000"
	const jsonType = "application/json"
	const admin = "admin"
	for _, method := range []string{"GET", "PATCH"} {
		call(method, path, "", "1", origin, jsonType, "", 401)
		call(method, path, "lector", "1", origin, jsonType, "", 403)
		call(method, path, admin, "", origin, jsonType, "", 403)
		call(method, path, admin, "1", "http://otro.test", jsonType, "", 403)
	}
	call("PATCH", path, admin, "1", origin, "text/plain", "{}", 415)
	for _, invalid := range []string{
		`{}`, `null`, `[]`, `{"intervaloMonitoreo":`, `{"intervaloMonitoreo":null}`, `{"intervaloMonitoreo":90}`,
		`{"intervaloMonitoreo":"999ms"}`, `{"intervaloMonitoreo":"24h1ns"}`,
		`{"umbralFallosAlerta":null}`, `{"umbralFallosAlerta":2.5}`, `{"umbralFallosAlerta":"2"}`,
		`{"umbralFallosAlerta":1}`, `{"umbralFallosAlerta":101}`, `{"MONITOR_ENABLED":true}`,
		`{"umbralAltoPct":null}`, `{"umbralAltoPct":80.5}`, `{"umbralAltoPct":"80"}`, `{"umbralAltoPct":0}`,
		`{"umbralAltoPct":95}`, `{"umbralMuyAltoPct":80}`, `{"umbralMuyAltoPct":101}`,
		`{"muestrasUmbral":0}`, `{"muestrasUmbral":101}`, `{"muestrasResolucion":0}`,
		`{"margenResolucionPct":0}`, `{"margenResolucionPct":80}`, `{"umbralAltoPct":5}`,
		`{"umbralAltoPct":50,"margenResolucionPct":50}`,
	} {
		call("PATCH", path, admin, "1", origin, jsonType, invalid, 400)
	}
	const defaults = `"umbralAltoPct":80,"umbralMuyAltoPct":95,"muestrasUmbral":3,"margenResolucionPct":5,"muestrasResolucion":2`
	assertAuditJSON(t, call("GET", path, admin, "1", origin, "", "", 200), `{"intervaloMonitoreo":"1m0s","umbralFallosAlerta":3,`+defaults+`}`)
	for range 2 {
		assertAuditJSON(t, call("PATCH", path, admin, "1", origin, jsonType, `{"intervaloMonitoreo":"90s"}`, 200), `{"intervaloMonitoreo":"1m30s","umbralFallosAlerta":3,`+defaults+`}`)
	}
	data := call("GET", "/api/auditoria?recurso=configuracion&recursoId=1", admin, "", origin, "", "", 200)
	if bytes.Count(data, []byte(`"accion":"configuracion.editar"`)) != 1 ||
		!bytes.Contains(data, []byte(`"antes":"1m0s","despues":"1m30s"`)) {
		t.Fatalf("auditoría de configuración inesperada: %s", data)
	}

	// Umbrales: se aplican en conjunto, se validan contra los valores
	// guardados y quedan en la bitácora solo los que cambiaron.
	assertAuditJSON(t, call("PATCH", path, admin, "1", origin, jsonType,
		`{"umbralAltoPct":70,"umbralMuyAltoPct":90,"muestrasUmbral":4,"margenResolucionPct":10,"muestrasResolucion":3}`, 200),
		`{"intervaloMonitoreo":"1m30s","umbralFallosAlerta":3,"umbralAltoPct":70,"umbralMuyAltoPct":90,"muestrasUmbral":4,"margenResolucionPct":10,"muestrasResolucion":3}`)
	call("PATCH", path, admin, "1", origin, jsonType, `{"umbralAltoPct":10}`, 400) // el margen 10 ya no sería menor
	call("PATCH", path, admin, "1", origin, jsonType, `{"umbralMuyAltoPct":70}`, 400)
	thresholds, err := store.Thresholds(ctx)
	if err != nil || thresholds != (monitoring.AlertThresholds{HighPercent: 70, VeryHighPercent: 90, SamplesToOpen: 4, ResolveMarginPercent: 10, SamplesToResolve: 3}) {
		t.Fatalf("umbrales guardados inesperados: %+v, %v", thresholds, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE monitor_settings SET umbral_alto_pct=75 WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	// Otra réplica cambió la base: la respuesta la refleja sin reiniciar.
	if !bytes.Contains(call("GET", path, admin, "1", origin, "", "", 200), []byte(`"umbralAltoPct":75`)) {
		t.Fatal("GET debe leer los umbrales de PostgreSQL")
	}
	if _, err := pool.Exec(ctx, "UPDATE monitor_settings SET margen_resolucion_pct=80 WHERE id=1"); err == nil {
		t.Fatal("el CHECK debía rechazar un margen mayor que el umbral alto")
	}
	data = call("GET", "/api/auditoria?recurso=configuracion&recursoId=1", admin, "", origin, "", "", 200)
	if bytes.Count(data, []byte(`"accion":"configuracion.editar"`)) != 2 ||
		!bytes.Contains(data, []byte(`"margenResolucionPct":{"antes":5,"despues":10}`)) ||
		bytes.Contains(data, []byte(`"intervaloMonitoreo":{"antes":"1m30s"`)) {
		t.Fatalf("auditoría de umbrales inesperada: %s", data)
	}

	if _, err := pool.Exec(ctx, `ALTER TABLE audit_log ADD CHECK
		(accion <> 'configuracion.editar' OR (detalle->'cambios'->'umbralFallosAlerta') IS NULL)`); err != nil {
		t.Fatal(err)
	}
	_, previous := store.Snapshot()
	call("PATCH", path, admin, "1", origin, jsonType, `{"umbralFallosAlerta":5}`, 500)
	current, changed := store.Snapshot()
	if current.FailureThreshold != 3 || changed != previous {
		t.Fatalf("se publicó un cambio cuya auditoría falló: %+v", current)
	}
	t.Setenv("MONITOR_INTERVAL", "inválido")
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "7")
	restarted, err := NewMonitorSettingsStore(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := restarted.Snapshot()
	if got != (monitoring.Settings{Interval: 90 * time.Second, FailureThreshold: 7}) {
		t.Fatalf("persistencia, rollback o precedencia incorrectos: %+v", got)
	}
}

func TestConcurrentMonitorSettingsUpdates(t *testing.T) {
	t.Setenv("MONITOR_INTERVAL", "60s")
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "3")
	pool := testDatabase(t)
	ctx := audit.WithActor(t.Context(), audit.Actor{ID: 1, Name: "Admin de prueba"})
	store, err := NewMonitorSettingsStore(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 12 {
		interval := time.Duration(90+i) * time.Second
		threshold := 4 + i
		patches := []monitoring.SettingsPatch{{Interval: &interval}, {FailureThreshold: &threshold}}
		start := make(chan struct{})
		var writers sync.WaitGroup
		for _, patch := range patches {
			writers.Go(func() {
				<-start
				if _, err := store.Patch(ctx, patch); err != nil {
					t.Error(err)
				}
			})
		}
		close(start)
		writers.Wait()
		got, _ := store.Snapshot()
		if got != (monitoring.Settings{Interval: interval, FailureThreshold: threshold}) {
			t.Fatalf("actualizaciones perdidas en la vuelta %d: %+v", i, got)
		}
	}
	entries, err := NewAuditStore(pool).List(ctx, audit.Query{Resource: "configuracion", Limit: 100})
	if err != nil || len(entries) != 24 {
		t.Fatalf("se esperaba una entrada por cada cambio: %d, %v", len(entries), err)
	}
}

func TestMonitorSettingsMigrationUpDownUp(t *testing.T) {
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
	for _, version := range []int64{15, 16, 15, 16} {
		move := provider.UpTo
		if version == 15 {
			move = provider.DownTo
		}
		if _, err := move(ctx, version); err != nil {
			t.Fatalf("migración hacia %d: %v", version, err)
		}
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass('monitor_settings') IS NOT NULL`).Scan(&exists); err != nil || exists != (version == 16) {
			t.Fatalf("esquema inesperado en %d: %t, %v", version, exists, err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO audit_log(user_id,user_name,accion,recurso,recurso_id,detalle)
		VALUES (1,'Admin','configuracion.editar','configuracion',1,'{"cambios":{"umbralFallosAlerta":{"antes":3,"despues":4}}}')`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 15); err == nil || !strings.Contains(err.Error(), "existe auditoría de configuración") {
		t.Fatalf("Down debía rechazar la reversión: %v", err)
	}
	version, err := provider.GetDBVersion(ctx)
	if err != nil || version != 16 {
		t.Fatalf("Down fallido cambió la versión: %d, %v", version, err)
	}
	entries, err := NewAuditStore(pool).List(ctx, audit.Query{Resource: "configuracion", Limit: 10})
	if err != nil || len(entries) != 1 || entries[0].Action != "configuracion.editar" {
		t.Fatalf("Down fallido alteró el historial: %+v, %v", entries, err)
	}
	assertAuditJSON(t, entries[0].Detail, `{"cambios":{"umbralFallosAlerta":{"antes":3,"despues":4}}}`)
	if _, err := NewMonitorSettingsStore(ctx, pool); err != nil {
		t.Fatalf("Down fallido alteró la tabla de configuración: %v", err)
	}
}
