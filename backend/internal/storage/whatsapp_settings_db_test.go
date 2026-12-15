package storage

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/notifications"
	"monitor-red/backend/internal/whatsapp"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func (a *waAPI) settings(status int, method, token, body string) string {
	a.t.Helper()
	req := httptest.NewRequest(method, "/api/configuracion/whatsapp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Protection", "1")
	if token == "sin-csrf" {
		token = "admin"
		req.Header.Del("X-CSRF-Protection")
	}
	req.Header.Set("Cookie", "monitor_red_session="+token)
	resp, err := a.app.Test(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	var data json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || resp.StatusCode != status {
		a.t.Fatalf("%s %s %s: estado %d, se esperaba %d: %s (%v)", method, token, body, resp.StatusCode, status, data, err)
	}
	return string(data)
}

func TestWhatsAppSettingsRoutes(t *testing.T) {
	a := newWhatsAppAPI(t)
	for _, method := range []string{"GET", "PATCH"} {
		a.settings(401, method, "", `{"activo":false}`)
		a.settings(403, method, "lector", `{"activo":false}`)
		a.settings(403, method, "sin-csrf", `{"activo":false}`)
	}
	const defaults = `{"activo":true,"niveles":["medio","critico","estable"],"antispamMinutos":15}`
	assertAuditJSON(t, []byte(a.settings(200, "GET", "admin", "")), defaults)
	for _, body := range []string{`{}`, `null`, `[]`, `{"activo":null}`, `{"activo":"si"}`, `{"niveles":null}`, `{"niveles":[]}`, `{"niveles":["estable"]}`,
		`{"niveles":["critica"]}`, `{"niveles":[null]}`, `{"niveles":"medio"}`, `{"antispamMinutos":-1}`, `{"antispamMinutos":1441}`,
		`{"antispamMinutos":1.5}`, `{"ultimaLimpieza":"x"}`, `{"activo":false,"otro":1}`} {
		a.settings(400, "PATCH", "admin", body)
	}
	assertAuditJSON(t, []byte(a.settings(200, "GET", "admin", "")), defaults)

	const changed = `{"activo":false,"niveles":["bajo","critico"],"antispamMinutos":0}`
	for range 2 { // repetirlo no crea otra entrada
		assertAuditJSON(t, []byte(a.settings(200, "PATCH", "admin", `{"activo":false,"niveles":["critico","bajo","critico"],"antispamMinutos":0}`)), changed)
	}
	assertAuditJSON(t, []byte(a.settings(200, "GET", "admin", "")), changed)
	entries, err := NewAuditStore(a.pool).List(t.Context(), audit.Query{Resource: "configuracion", Limit: 10})
	if err != nil || len(entries) != 1 || entries[0].Action != "configuracion.editar_whatsapp" || entries[0].UserID != 1 || entries[0].ResourceID != 2 {
		t.Fatalf("bitácora: %+v, %v", entries, err)
	}
	assertAuditJSON(t, entries[0].Detail, `{"cambios":{"activo":{"antes":true,"despues":false},
"niveles":{"antes":"medio, critico, estable","despues":"bajo, critico"},"antispamMinutos":{"antes":15,"despues":0}}}`)
	a.settings(200, "PATCH", "admin", `{"antispamMinutos":30}`)
	if !strings.Contains(a.settings(200, "GET", "admin", ""), `"activo":false`) {
		t.Fatal("un campo omitido debe conservarse")
	}
}

// El monitoreo y el worker de la otra réplica respetan lo que se guardó por la
// API, sin reiniciar: niveles, anti-spam y switch.
func TestWhatsAppSettingsApplyToTheOtherReplica(t *testing.T) {
	a := newWhatsAppAPI(t)
	ctx := context.Background()
	replica, err := pgxpool.New(ctx, a.pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer replica.Close()
	if _, err := a.pool.Exec(ctx, `UPDATE monitor_settings SET muestras_umbral=1,muestras_resolucion=1`); err != nil {
		t.Fatal(err)
	}
	r1, r2 := newDeviceRecorder(t, replica, "R1"), newDeviceRecorder(t, replica, "R2")
	worker := whatsapp.Worker{Cola: NewWhatsAppQueue(replica), Enviador: whatsapp.EnviadorLog{Logf: t.Logf}, Logf: t.Logf}
	levels := func() map[string]int {
		n := map[string]int{}
		for _, r := range waRows(t, a.pool) {
			if r.userID == 1 {
				n[r.level+"/"+r.state]++
			}
		}
		return n
	}
	want := func(step string, expected map[string]int) {
		t.Helper()
		if _, err := worker.Ciclo(ctx); err != nil {
			t.Fatal(err)
		}
		if got := levels(); !reflect.DeepEqual(got, expected) {
			t.Fatalf("%s: %v, se esperaba %v", step, got, expected)
		}
	}
	cpu := func(v int) *int { return &v }

	// De fábrica: con CPU al 96 % avisa la de nivel medio y no la de bajo. Al
	// normalizarse, el estable sale solo para la que se avisó.
	r1.record(true, cpu(96))
	want("bajo apagado", map[string]int{"medio/enviado": 1})
	r1.record(true, cpu(10))
	want("estable", map[string]int{"medio/enviado": 1, "estable/enviado": 1})

	// Con bajo encendido y medio y estable apagados. El anti-spam en 0 deja repetir.
	a.settings(200, "PATCH", "admin", `{"niveles":["bajo"],"antispamMinutos":0}`)
	r1.record(true, cpu(96))
	r1.record(true, cpu(10))
	want("solo bajo", map[string]int{"medio/enviado": 1, "estable/enviado": 1, "bajo/enviado": 1})
	r1.record(true, cpu(85))
	want("sin anti-spam", map[string]int{"medio/enviado": 1, "estable/enviado": 1, "bajo/enviado": 2})
	r1.record(true, cpu(10))
	a.settings(200, "PATCH", "admin", `{"antispamMinutos":60}`)
	r1.record(true, cpu(85))
	want("con anti-spam", map[string]int{"medio/enviado": 1, "estable/enviado": 1, "bajo/enviado": 2})

	// Apagar el switch descarta lo pendiente y no encola más.
	a.settings(200, "PATCH", "admin", `{"niveles":["critico"]}`)
	r2.outage()
	a.settings(200, "PATCH", "admin", `{"activo":false}`)
	want("switch apagado", map[string]int{"medio/enviado": 1, "estable/enviado": 1, "bajo/enviado": 2, "critico/fallido": 1})
}

// La campana dice si ese mismo aviso se mandó por WhatsApp a esa persona.
func TestNotificationShowsWhatsAppState(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	seedWhatsAppUsers(t, pool)
	if _, err := pool.Exec(ctx, `UPDATE users SET whatsapp_activo=FALSE WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	device := newDeviceRecorder(t, pool, "R1")
	device.outage()
	inbox := NewNotificationStore(pool)
	state := func(user int64) map[string]string {
		t.Helper()
		items, _, err := inbox.List(ctx, notifications.Query{UserID: user, Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, item := range items {
			got[*item.Type] = "null"
			if item.WhatsApp != nil {
				got[*item.Type] = *item.WhatsApp
			}
		}
		return got
	}
	if got := state(1); !reflect.DeepEqual(got, map[string]string{notifications.AlertOpened: "pendiente"}) {
		t.Fatalf("recién abierta: %v", got)
	}
	worker := whatsapp.Worker{Cola: NewWhatsAppQueue(pool), Enviador: whatsapp.EnviadorLog{Logf: t.Logf}, Logf: t.Logf}
	if _, err := worker.Ciclo(ctx); err != nil {
		t.Fatal(err)
	}
	device.record(true, nil)
	if _, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET estado_envio='fallido' WHERE nivel=$1`, alerts.LevelStable); err != nil {
		t.Fatal(err)
	}
	if got := state(1); !reflect.DeepEqual(got, map[string]string{notifications.AlertOpened: "enviado", notifications.AlertResolved: "fallido"}) {
		t.Fatalf("abierta y resuelta: %v", got)
	}
	if got := state(2); !reflect.DeepEqual(got, map[string]string{notifications.AlertOpened: "null", notifications.AlertResolved: "null"}) {
		t.Fatalf("sin WhatsApp: %v", got)
	}
	items, _, err := inbox.List(ctx, notifications.Query{UserID: 1, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if read, err := inbox.MarkRead(ctx, 1, items[0].ID); err != nil || read.WhatsApp == nil || *read.WhatsApp != "fallido" {
		t.Fatalf("al marcar como leída: %+v, %v", read, err)
	}
}

func TestWhatsAppLevelsMigrationUpDownUp(t *testing.T) {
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
	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET antispam_minutos=42`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 22); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 23); err != nil {
		t.Fatal(err)
	}
	got, err := NewWhatsAppQueue(pool).Ajustes(ctx)
	if err != nil || !reflect.DeepEqual(got, whatsapp.Ajustes{Activo: true, Niveles: []string{"medio", "critico", "estable"}, AntispamMinutos: 42}) {
		t.Fatalf("ajustes tras volver a subir: %+v, %v", got, err)
	}
	for _, invalid := range []string{`{}`, `{estable}`, `{critica}`, `{medio,NULL}`} {
		if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET niveles=$1::text::text[]`, invalid); err == nil {
			t.Errorf("el CHECK debía rechazar %s", invalid)
		}
	}
}
