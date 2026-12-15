package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"
	api "monitor-red/backend/internal/http"
)

func TestOperatorAccess(t *testing.T) {
	pool := testDatabase(t)
	seedWhatsAppUsers(t, pool)
	if _, err := pool.Exec(t.Context(), `INSERT INTO user_roles VALUES (2,'operador')`); err != nil {
		t.Fatal(err)
	}
	sessions := &auditSessions{items: map[string]auth.Session{
		"admin":    {UserID: 1, Role: auth.Admin, Version: 1},
		"operador": {UserID: 2, Role: auth.Operator, Version: 1},
		"lector":   {UserID: 2, Role: auth.Reader, Version: 1},
	}}
	a, err := api.NewAuthentication(NewUserStore(pool), sessions, time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	app := api.New(nil, "http://localhost:3000", pool.Ping, a, nil, nil, NewAlertStore(pool), NewTicketStore(pool), nil, nil, NewNotificationStore(pool), nil, nil, nil, NewWhatsAppHistoryStore(pool))
	call := func(role, method, path, body string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
		req.Header.Set("Cookie", "monitor_red_session="+role)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Protection", "1")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("%s %s como %s: %d, %s, %v", method, path, role, res.StatusCode, data, err)
		}
		return data
	}
	for _, role := range []string{"admin", "operador"} {
		data := call(role, "GET", "usuarios/asignables", "", 200)
		assertAuditJSON(t, data, `{"items":[{"id":1,"nombre":"Admin de prueba"},{"id":2,"nombre":"Lector de prueba"},{"id":4,"nombre":"Sin WhatsApp"}]}`)
	}
	call("lector", "GET", "usuarios/asignables", "", 403)
	call("operador", "GET", "usuarios", "", 403)
	data := call("operador", "POST", "tickets", `{"titulo":"Revisar","asignadoA":1}`, 201)
	var ticket struct{ ID int64 }
	if err := json.Unmarshal(data, &ticket); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("tickets/%d", ticket.ID)
	call("operador", "PATCH", path, `{"estado":"En progreso","asignadoA":2}`, 200)
	call("operador", "POST", path+"/comentarios", `{"texto":"En revisión"}`, 201)
	call("lector", "POST", path+"/comentarios", `{"texto":"En revisión"}`, 403)

	wa := &waAPI{t: t, pool: pool, app: app}
	wa.seedHistory()
	if len(wa.ids("", "operador")) != 5 || len(wa.ids("", "lector")) != 2 {
		t.Fatal("alcance del historial incorrecto")
	}
	wa.want(200, "GET", "/1", "operador", "")
	wa.want(200, "PATCH", "/1", "operador", `{"nota":"Revisado","estadoAtencion":"atendida"}`)
	wa.want(403, "DELETE", "/1", "operador", "")
	wa.want(404, "GET", "/1", "lector", "")
	wa.want(404, "PATCH", "/1", "lector", `{"nota":"Ajena"}`)
	if entries := wa.audit(); len(entries) != 1 || entries[0].UserID != 2 {
		t.Fatal("actor incorrecto en la bitácora")
	}
}
