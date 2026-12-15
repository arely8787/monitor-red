package http

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/auth"

	"github.com/gofiber/fiber/v3"
)

type alertListFixture struct {
	query alerts.Query
}

func (f *alertListFixture) List(_ context.Context, query alerts.Query) ([]alerts.Alert, error) {
	f.query = query
	return []alerts.Alert{{ID: 6}, {ID: 5}}, nil
}

func (f *alertListFixture) Get(context.Context, int64) (alerts.Alert, error) {
	return alerts.Alert{}, alerts.ErrNotFound
}

func (f *alertListFixture) Resolve(context.Context, int64, int64) (alerts.Alert, error) {
	return alerts.Alert{}, alerts.ErrNotFound
}

func TestActiveAlertFiltersAndCursor(t *testing.T) {
	repository := &alertListFixture{}
	app := fiber.New()
	app.Get("/activas", alertHandler{repository: repository}.active)
	response, err := app.Test(httptest.NewRequest("GET", "/activas?deviceId=3&severidad=critico&cursor=7&limit=1", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
	query := repository.query
	if query.DeviceID == nil || *query.DeviceID != 3 || query.Cursor == nil || *query.Cursor != 7 ||
		query.Severity != "critico" || query.State != "abierta" || query.Limit != 2 {
		t.Fatalf("unexpected query: %+v", query)
	}
	var page struct {
		Items      []alerts.Alert `json:"items"`
		NextCursor *int64         `json:"nextCursor"`
	}
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != 6 || page.NextCursor == nil || *page.NextCursor != 6 {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestInvalidAlertFilters(t *testing.T) {
	app := fiber.New()
	app.Get("/activas", alertHandler{repository: &alertListFixture{}}.active)
	for _, query := range []string{"estado=resuelta", "severidad=grave", "severidad=critica", "limit=101", "cursor=0", "deviceId=-1"} {
		t.Run(query, func(t *testing.T) {
			response, err := app.Test(httptest.NewRequest("GET", "/activas?"+query, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != 400 {
				t.Fatalf("status = %d", response.StatusCode)
			}
		})
	}
}

type alertTicketFixture struct{ items map[int64]alerts.Alert }

func (f alertTicketFixture) List(context.Context, alerts.Query) ([]alerts.Alert, error) {
	return []alerts.Alert{f.items[2], f.items[1]}, nil
}
func (f alertTicketFixture) Get(_ context.Context, id int64) (alerts.Alert, error) {
	item, ok := f.items[id]
	if !ok {
		return alerts.Alert{}, alerts.ErrNotFound
	}
	return item, nil
}
func (f alertTicketFixture) Resolve(_ context.Context, id, _ int64) (alerts.Alert, error) {
	item, ok := f.items[id]
	if !ok {
		return alerts.Alert{}, alerts.ErrNotFound
	}
	item.State = "resuelta"
	return item, nil
}

func TestAlertsIncludeTicketID(t *testing.T) {
	ticketID := int64(9)
	fixture := alertTicketFixture{items: map[int64]alerts.Alert{
		1: {ID: 1, State: "abierta", TicketID: &ticketID},
		2: {ID: 2, State: "abierta"},
	}}
	h := alertHandler{repository: fixture}
	app := fiber.New()
	app.Get("/api/alertas", h.list)
	app.Get("/api/alertas/activas", h.active)
	app.Get("/api/alertas/:id", h.get)
	app.Patch("/api/alertas/:id", asUser(auth.User{ID: 1, Role: auth.Admin}), h.resolve)

	call := func(method, path, body string) map[string]json.RawMessage {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != 200 {
			t.Fatalf("%s %s: estado = %d", method, path, response.StatusCode)
		}
		var result map[string]json.RawMessage
		if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	ticketOf := func(route string, alert map[string]json.RawMessage, want string) {
		t.Helper()
		got, exists := alert["ticketId"]
		if !exists || string(got) != want {
			t.Errorf("%s: ticketId = %s, se esperaba %s", route, got, want)
		}
	}
	for _, path := range []string{"/api/alertas", "/api/alertas/activas"} {
		var items []map[string]json.RawMessage
		if err := json.Unmarshal(call("GET", path, "")["items"], &items); err != nil {
			t.Fatal(err)
		}
		ticketOf(path+" sin ticket", items[0], "null")
		ticketOf(path+" con ticket", items[1], "9")
	}
	ticketOf("detalle", call("GET", "/api/alertas/1", ""), "9")
	ticketOf("detalle sin ticket", call("GET", "/api/alertas/2", ""), "null")
	ticketOf("resolución", call("PATCH", "/api/alertas/1", `{"estado":"resuelta"}`), "9")
}

type alertResolutionFixture struct{ items map[int64]alerts.Alert }

func (f alertResolutionFixture) List(context.Context, alerts.Query) ([]alerts.Alert, error) {
	return []alerts.Alert{f.items[3], f.items[2], f.items[1]}, nil
}
func (f alertResolutionFixture) Get(_ context.Context, id int64) (alerts.Alert, error) {
	return f.items[id], nil
}

// Imita el repositorio: solo una alerta abierta cambia de fecha y origen.
func (f alertResolutionFixture) Resolve(_ context.Context, id, _ int64) (alerts.Alert, error) {
	item := f.items[id]
	if item.State == "abierta" {
		resolved, source := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC), alerts.ResolvedManually
		item.State, item.ResolvedAt, item.Resolution = "resuelta", &resolved, &source
		f.items[id] = item
	}
	return item, nil
}

func TestAlertsExposeResolutionSource(t *testing.T) {
	automatic := alerts.ResolvedAutomatically
	resolved := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	fixture := alertResolutionFixture{items: map[int64]alerts.Alert{
		1: {ID: 1, State: "abierta"},
		2: {ID: 2, State: "resuelta", ResolvedAt: &resolved, Resolution: &automatic},
		3: {ID: 3, State: "resuelta", ResolvedAt: &resolved},
	}}
	h := alertHandler{repository: fixture}
	app := fiber.New()
	app.Get("/api/alertas", h.list)
	app.Get("/api/alertas/:id", h.get)
	app.Patch("/api/alertas/:id", asUser(auth.User{ID: 1, Role: auth.Admin}), h.resolve)

	call := func(method, path, body string) []byte {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != 200 {
			t.Fatalf("%s %s: estado = %d", method, path, response.StatusCode)
		}
		return []byte(readBody(response.Body))
	}
	field := func(raw []byte, key string) string {
		t.Helper()
		var alert map[string]json.RawMessage
		if err := json.Unmarshal(raw, &alert); err != nil {
			t.Fatal(err)
		}
		value, exists := alert[key]
		if !exists {
			t.Fatalf("falta %q en %s", key, raw)
		}
		return string(value)
	}

	var page struct{ Items []json.RawMessage }
	if err := json.Unmarshal(call("GET", "/api/alertas", ""), &page); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"null", `"automatica"`, "null"} {
		if got := field(page.Items[i], "resolucion"); got != want {
			t.Errorf("item %d: resolucion = %s, se esperaba %s", i, got, want)
		}
	}
	if got := field(call("GET", "/api/alertas/2", ""), "resolucion"); got != `"automatica"` {
		t.Errorf("detalle: resolucion = %s", got)
	}

	first := call("PATCH", "/api/alertas/1", `{"estado":"resuelta"}`)
	if got := field(first, "resolucion"); got != `"manual"` {
		t.Fatalf("PATCH: resolucion = %s", got)
	}
	again := call("PATCH", "/api/alertas/1", `{"estado":"resuelta"}`)
	if field(again, "resolucion") != `"manual"` || field(again, "resolvedAt") != field(first, "resolvedAt") {
		t.Fatalf("repetir el PATCH debe conservar valor y fecha: %s / %s", first, again)
	}
	if got := field(call("PATCH", "/api/alertas/2", `{"estado":"resuelta"}`), "resolucion"); got != `"automatica"` {
		t.Errorf("un PATCH sobre una alerta resuelta sola no debe cambiar su origen: %s", got)
	}
}

// asUser simula la sesión que deja authentication.require.
func asUser(user auth.User) fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Locals(currentUserKey{}, user)
		return c.Next()
	}
}
