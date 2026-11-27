package http

import (
	"context"
	"encoding/json"
	"net/http/httptest"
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
