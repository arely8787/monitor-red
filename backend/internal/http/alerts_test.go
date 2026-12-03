package http

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"monitor-red/backend/internal/alerts"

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

func (f *alertListFixture) Resolve(context.Context, int64) (alerts.Alert, error) {
	return alerts.Alert{}, alerts.ErrNotFound
}

func TestActiveAlertFiltersAndCursor(t *testing.T) {
	repository := &alertListFixture{}
	app := fiber.New()
	app.Get("/activas", alertHandler{repository: repository}.active)
	response, err := app.Test(httptest.NewRequest("GET", "/activas?deviceId=3&severidad=critica&cursor=7&limit=1", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
	query := repository.query
	if query.DeviceID == nil || *query.DeviceID != 3 || query.Cursor == nil || *query.Cursor != 7 ||
		query.Severity != "critica" || query.State != "abierta" || query.Limit != 2 {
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
	for _, query := range []string{"estado=resuelta", "severidad=grave", "limit=101", "cursor=0", "deviceId=-1"} {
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
func (f alertTicketFixture) Resolve(_ context.Context, id int64) (alerts.Alert, error) {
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
	app.Patch("/api/alertas/:id", h.resolve)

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
