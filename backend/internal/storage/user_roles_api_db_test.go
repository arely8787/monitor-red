package storage

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"
	api "monitor-red/backend/internal/http"

	"github.com/gofiber/fiber/v3"
)

func TestUserRolesAPI(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	store := NewUserStore(pool)
	admin, err := store.Create(ctx, auth.User{Email: "admin@example.test", Name: "Admin", Roles: []string{auth.Reader, auth.Admin}}, "x", true)
	if err != nil {
		t.Fatal(err)
	}
	sessions := &auditSessions{items: map[string]auth.Session{"admin": {UserID: admin.ID, Role: auth.Admin, Version: admin.Version}}}
	a, err := api.NewAuthentication(store, sessions, time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	app := api.New(nil, "http://localhost:3000", pool.Ping, a, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	call := func(method, path, token, body string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
		req.Header.Set("Cookie", "monitor_red_session="+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Protection", "1")
		res, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("%s %s: esperado %d, recibido %d, %v", method, path, status, res.StatusCode, err)
		}
		return data
	}
	check := func(data []byte, want string) int64 {
		t.Helper()
		var u struct {
			ID    int64
			Roles json.RawMessage
			Rol   json.RawMessage
		}
		if err := json.Unmarshal(data, &u); err != nil || u.ID == 0 || u.Rol != nil {
			t.Fatalf("perfil de administración inválido: %v", err)
		}
		assertAuditJSON(t, u.Roles, want)
		return u.ID
	}
	create := func(i int, fields string, status int) []byte {
		t.Helper()
		body := fmt.Sprintf(`{"email":"u%d@example.test","nombre":"Prueba","password":%q,"telefonoWhatsapp":"7711234567"%s}`, i, rand.Text(), fields)
		return call("POST", "usuarios", "admin", body, status)
	}
	one, two, three := `["lector"]`, `["operador","lector"]`, `["admin","operador","lector"]`
	var target int64
	for i, roles := range []string{one, two, three} {
		id := check(create(i, `,"roles":`+roles, 201), roles)
		check(call("GET", fmt.Sprintf("usuarios/%d", id), "admin", "", 200), roles)
		if i == 1 {
			target = id
		}
		if i == 2 {
			call("PATCH", fmt.Sprintf("usuarios/%d", id), "admin", `{"activo":false}`, 200)
		}
	}
	path := fmt.Sprintf("usuarios/%d", target)
	create(9, "", 400)
	for _, field := range []string{`"roles":[]`, `"roles":null`, `"roles":"lector"`, `"roles":["otro"]`, `"roles":["lector","lector"]`, `"rol":"lector"`, `"rol":null,"roles":["lector"]`} {
		create(9, ","+field, 400)
		call("PATCH", path, "admin", `{"nombre":"Cambio",`+field+`}`, 400)
	}
	// La otra cuenta con admin está inactiva.
	for _, body := range []string{`{"roles":["operador","lector"]}`, `{"activo":false}`} {
		call("PATCH", "usuarios/1", "admin", body, 409)
	}
	for _, role := range []string{auth.Operator, auth.Reader} {
		sessions.items[role] = auth.Session{UserID: target, Version: 1, Role: role}
	}
	patch := func(roles string) {
		t.Helper()
		check(call("PATCH", path, "admin", `{"roles":`+roles+`}`, 200), roles)
	}
	check(call("PATCH", path, "admin", `{"roles":["lector","operador"]}`, 200), two)
	for _, token := range []string{"lector", "operador"} {
		call("GET", "auth/me", token, "", 200)
	}
	// Incluso las sesiones con roles que se mantienen deben caducar.
	patch(three)
	for _, token := range []string{"lector", "operador"} {
		call("GET", "auth/me", token, "", 401)
	}
	var detail []byte
	err = pool.QueryRow(ctx, `SELECT detalle FROM audit_log WHERE accion='usuario.editar' AND recurso_id=$1 AND user_id=$2`, target, admin.ID).Scan(&detail)
	if err != nil {
		t.Fatal(err)
	}
	assertAuditJSON(t, detail, `{"email":"u1@example.test","cambios":{"roles":{"antes":`+two+`,"despues":`+three+`}}}`)
	patch(one)
	patch(two)
	u, err := store.Get(ctx, target)
	if err != nil || u.Version != 4 || u.Name != "Prueba" {
		t.Fatalf("versión o nombre incorrecto: %d, %v", u.Version, err)
	}
	var edits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE accion='usuario.editar' AND recurso_id=$1`, target).Scan(&edits); err != nil || edits != 3 {
		t.Fatalf("ediciones registradas: %d, %v", edits, err)
	}
}

func TestConcurrentLastAdmin(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	store := NewUserStore(pool)
	var ids []int64
	for _, email := range []string{"a@example.test", "b@example.test"} {
		u, err := store.Create(ctx, auth.User{Email: email, Name: "Prueba", Roles: []string{auth.Reader, auth.Admin}}, "x", false)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, u.ID)
	}
	results := make(chan error, 2)
	for i, change := range []auth.Changes{{Active: new(false)}, {Roles: []string{auth.Reader}}} {
		go func() { _, err := store.Update(ctx, ids[i], change, nil); results <- err }()
	}
	var rejected int
	for range 2 {
		if err := <-results; errors.Is(err, auth.ErrLastAdmin) {
			rejected++
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if rejected != 1 {
		t.Fatalf("se esperaban un cambio y un rechazo, hubo %d rechazos", rejected)
	}
}
