package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"monitor-red/backend/internal/devices"

	"github.com/gofiber/fiber/v3"
)

type memoryRepository struct {
	items map[int64]devices.Device
	next  int64
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{items: map[int64]devices.Device{}, next: 1}
}

func (m *memoryRepository) List(context.Context) ([]devices.Device, error) {
	items := make([]devices.Device, 0, len(m.items))
	for _, item := range m.items {
		items = append(items, item)
	}
	return items, nil
}
func (m *memoryRepository) Get(_ context.Context, id int64) (devices.Device, error) {
	item, ok := m.items[id]
	if !ok {
		return devices.Device{}, devices.ErrNotFound
	}
	return item, nil
}
func (m *memoryRepository) Create(_ context.Context, input devices.Input) (devices.Device, error) {
	for _, existing := range m.items {
		if strings.EqualFold(existing.IP, input.IP) {
			return devices.Device{}, devices.ErrDuplicateIP
		}
	}
	item := deviceFromInput(m.next, input)
	m.items[m.next], m.next = item, m.next+1
	return item, nil
}
func (m *memoryRepository) Update(_ context.Context, id int64, input devices.Input) (devices.Device, error) {
	old, ok := m.items[id]
	if !ok {
		return devices.Device{}, devices.ErrNotFound
	}
	for otherID, existing := range m.items {
		if otherID != id && strings.EqualFold(existing.IP, input.IP) {
			return devices.Device{}, devices.ErrDuplicateIP
		}
	}
	item := deviceFromInput(id, input)
	item.Estado = old.Estado
	m.items[id] = item
	return item, nil
}
func (m *memoryRepository) Delete(_ context.Context, id int64) error {
	if _, ok := m.items[id]; !ok {
		return devices.ErrNotFound
	}
	delete(m.items, id)
	return nil
}
func deviceFromInput(id int64, input devices.Input) devices.Device {
	return devices.Device{ID: id, Nombre: input.Nombre, IP: input.IP, Tipo: input.Tipo, Ubicacion: input.Ubicacion, Descripcion: input.Descripcion, Estado: "desconocido", Metodo: input.Metodo, Fabricante: input.Fabricante, Modelo: input.Modelo, UltimoPing: "2026-01-01T00:00:00Z"}
}

func TestCreateDeviceReturnsFrontendContractWithoutSNMPCommunity(t *testing.T) {
	app := testDevices(newMemoryRepository())
	body := `{"nombre":"Router principal","ip":"10.0.0.1","tipo":"router","ubicacion":"Sala","metodo":"snmp","descripcion":"Borde","comunidadSnmp":"secret"}`
	request := httptest.NewRequest("POST", "/api/dispositivos", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 201 {
		t.Fatalf("estado = %d, cuerpo: %s", response.StatusCode, readBody(response.Body))
	}
	var result map[string]any
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result["estado"] != "desconocido" {
		t.Fatalf("estado inicial = %#v", result["estado"])
	}
	if _, exists := result["comunidadSnmp"]; exists {
		t.Fatal("la comunidad SNMP no debe devolverse")
	}
	for _, key := range []string{"id", "nombre", "ip", "tipo", "ubicacion", "cpu", "memoria", "uptime", "metodo", "fabricante", "modelo", "ultimoPing"} {
		if _, exists := result[key]; !exists {
			t.Errorf("falta %q en la respuesta", key)
		}
	}
}

func TestHandlerErrors(t *testing.T) {
	app := testDevices(newMemoryRepository())
	cases := []struct {
		name, method, path, body string
		status                   int
	}{
		{"id inválido", "GET", "/api/dispositivos/cero", "", 400},
		{"no encontrado", "GET", "/api/dispositivos/99", "", 404},
		{"validación", "POST", "/api/dispositivos", `{"nombre":"","ip":"no válido","tipo":"router","metodo":"ping"}`, 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tc.status {
				t.Fatalf("estado = %d, cuerpo: %s", response.StatusCode, readBody(response.Body))
			}
			var payload map[string]string
			if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			if payload["message"] == "" {
				t.Fatal("la respuesta de error debe contener message")
			}
		})
	}
}

func TestDuplicateIPReturnsConflict(t *testing.T) {
	repository := newMemoryRepository()
	_, _ = repository.Create(context.Background(), devices.Input{Nombre: "uno", IP: "10.0.0.1", Tipo: "router", Metodo: "ping"})
	app := testDevices(repository)
	request := httptest.NewRequest("POST", "/api/dispositivos", strings.NewReader(`{"nombre":"dos","ip":"10.0.0.1","tipo":"router","metodo":"ping"}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 409 {
		t.Fatalf("estado = %d", response.StatusCode)
	}
}

func readBody(body io.Reader) string { bytes, _ := io.ReadAll(body); return string(bytes) }

func TestReadiness(t *testing.T) {
	for _, test := range []struct {
		name       string
		pingError  error
		wantStatus int
		wantBody   string
	}{
		{name: "available", wantStatus: 200, wantBody: `{"status":"ok"}`},
		{name: "unavailable", pingError: errors.New("internal database error"), wantStatus: 503, wantBody: `{"status":"unavailable"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := newApp([]string{"http://localhost:3000"}, func(ctx context.Context) error {
				if _, ok := ctx.Deadline(); !ok {
					t.Error("database check requires a deadline")
				}
				return test.pingError
			})
			response, err := app.Test(httptest.NewRequest("GET", "/readyz", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != test.wantStatus || string(body) != test.wantBody {
				t.Fatalf("got %d %s, want %d %s", response.StatusCode, body, test.wantStatus, test.wantBody)
			}

			liveness, err := app.Test(httptest.NewRequest("GET", "/healthz", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer liveness.Body.Close()
			if liveness.StatusCode != 200 {
				t.Fatalf("liveness returned %d", liveness.StatusCode)
			}
		})
	}
}

func testDevices(repository devices.Repository) *fiber.App {
	app := newApp([]string{"http://localhost:3000"}, func(context.Context) error { return nil })
	h := Handler{repository: repository}
	app.Post("/api/dispositivos", h.create)
	app.Put("/api/dispositivos/:id", h.update)
	app.Get("/api/dispositivos/:id", h.get)
	app.Delete("/api/dispositivos/:id", h.delete)
	return app
}

func TestDeviceDescriptionRoundTrip(t *testing.T) {
	app := testDevices(newMemoryRepository())
	send := func(method, path, body string, want int) map[string]any {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != want {
			t.Fatalf("%s %s: estado = %d, cuerpo: %s", method, path, response.StatusCode, readBody(response.Body))
		}
		var result map[string]any
		if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}

	created := send("POST", "/api/dispositivos", `{"nombre":"Router","ip":"10.0.0.1","tipo":"router","metodo":"ping","descripcion":"  Borde norte  "}`, 201)
	if created["descripcion"] != "Borde norte" {
		t.Fatalf("descripcion en alta = %#v", created["descripcion"])
	}
	if got := send("GET", "/api/dispositivos/1", "", 200)["descripcion"]; got != "Borde norte" {
		t.Fatalf("descripcion en detalle = %#v", got)
	}
	updated := send("PUT", "/api/dispositivos/1", `{"nombre":"Router 2","ip":"10.0.0.1","tipo":"router","metodo":"ping","descripcion":"Borde norte"}`, 200)
	if updated["descripcion"] != "Borde norte" || updated["nombre"] != "Router 2" {
		t.Fatalf("PUT que reenvía la descripcion no la conservó: %#v", updated)
	}
	if got := send("GET", "/api/dispositivos/1", "", 200)["descripcion"]; got != "Borde norte" {
		t.Fatalf("descripcion tras PUT = %#v", got)
	}
	cleared := send("PUT", "/api/dispositivos/1", `{"nombre":"Router 2","ip":"10.0.0.1","tipo":"router","metodo":"ping"}`, 200)
	if got, exists := cleared["descripcion"]; !exists || got != "" {
		t.Fatalf("descripcion vacía debe devolverse como \"\": %#v", got)
	}
}

func TestDeviceEmptyVendorAndModelAreEmptyStrings(t *testing.T) {
	app := testDevices(newMemoryRepository())
	request := httptest.NewRequest("POST", "/api/dispositivos", strings.NewReader(`{"nombre":"Switch","ip":"10.0.0.2","tipo":"switch","metodo":"ping","fabricante":"  ","modelo":""}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 201 {
		t.Fatalf("estado = %d, cuerpo: %s", response.StatusCode, readBody(response.Body))
	}
	var result map[string]any
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"fabricante", "modelo"} {
		if value, exists := result[key]; !exists || value != "" {
			t.Errorf("%s = %#v, se esperaba \"\"", key, value)
		}
	}
}

func TestDeviceMetricsAreNullWhenUnmeasured(t *testing.T) {
	repository := newMemoryRepository()
	created, _ := repository.Create(context.Background(), devices.Input{Nombre: "uno", IP: "10.0.0.9", Tipo: "router", Metodo: "ping"})
	cpu, memory := 12, 28.3
	measured := created
	measured.ID, measured.IP, measured.CPU, measured.Memoria = 2, "10.0.0.10", &cpu, &memory
	repository.items[2] = measured
	app := testDevices(repository)
	for id, want := range map[string][2]string{"1": {"null", "null"}, "2": {"12", "28.3"}} {
		response, err := app.Test(httptest.NewRequest("GET", "/api/dispositivos/"+id, nil))
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if string(body["cpu"]) != want[0] || string(body["memoria"]) != want[1] {
			t.Errorf("dispositivo %s: cpu = %s, memoria = %s", id, body["cpu"], body["memoria"])
		}
		if uptime, exists := body["uptime"]; !exists || string(uptime) != "null" {
			t.Errorf("dispositivo %s: uptime = %s, se esperaba null", id, uptime)
		}
	}
}
