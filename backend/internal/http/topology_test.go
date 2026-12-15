package http

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/topology"
)

type memoryTopology struct {
	links []topology.StoredLink
	next  int64
	now   time.Time
}

func (m *memoryTopology) observationsFor() map[int64]topology.Observation {
	up := "up"
	return map[int64]topology.Observation{1: {SampledAt: m.now, Interfaces: []monitoring.Interface{{Name: "GigabitEthernet1", OperStatus: &up}}}}
}
func (m *memoryTopology) Snapshot(context.Context) ([]topology.Node, []topology.StoredLink, map[int64]topology.Observation, error) {
	return []topology.Node{{ID: 1, Name: "R1", Type: "router", IP: "192.168.122.187", Status: "online"}}, m.links, m.observationsFor(), nil
}
func (m *memoryTopology) Create(_ context.Context, input topology.Input) (topology.StoredLink, map[int64]topology.Observation, error) {
	endpoints, description, err := topology.Validate(input)
	if err != nil {
		return topology.StoredLink{}, nil, err
	}
	for _, endpoint := range endpoints {
		if endpoint.DeviceID != nil && *endpoint.DeviceID != 1 {
			return topology.StoredLink{}, nil, topology.ErrDeviceNotFound
		}
		for _, link := range m.links {
			for _, used := range link.Endpoints {
				if endpoint.DeviceID != nil && used.DeviceID != nil && *used.DeviceID == *endpoint.DeviceID && *used.Interface == *endpoint.Interface {
					return topology.StoredLink{}, nil, topology.ErrInterfaceInUse
				}
			}
		}
	}
	m.next++
	link := topology.StoredLink{ID: m.next, Description: description, Endpoints: endpoints, CreatedAt: m.now}
	m.links = append(m.links, link)
	return link, m.observationsFor(), nil
}
func (m *memoryTopology) Delete(_ context.Context, id int64) error {
	for i, link := range m.links {
		if link.ID == id {
			m.links = append(m.links[:i], m.links[i+1:]...)
			return nil
		}
	}
	return topology.ErrNotFound
}

type topologySettings struct{ interval time.Duration }

func (s *topologySettings) Snapshot() (monitoring.Settings, <-chan struct{}) {
	return monitoring.Settings{Interval: s.interval}, nil
}

func TestTopologyRoutes(t *testing.T) {
	adminToken, readerToken := strings.Repeat("E", 43), strings.Repeat("F", 43)
	users := &memoryUsers{next: 3, items: map[int64]auth.User{1: {ID: 1, Role: auth.Admin, Active: true}, 2: {ID: 2, Role: auth.Reader, Active: true}}}
	sessions := &memorySessions{items: map[string]auth.Session{adminToken: {UserID: 1, Role: auth.Admin}, readerToken: {UserID: 2, Role: auth.Reader}}}
	authentication := &Authentication{Users: users, Sessions: sessions, TTL: time.Hour}
	now := time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC)
	repository := &memoryTopology{now: now}
	settings := &topologySettings{interval: time.Minute}
	h := topologyHandler{repository: repository, settings: settings, now: func() time.Time { return now }}
	app := newApp([]string{"http://localhost:3000"}, func(context.Context) error { return nil })
	protectWrite := csrf([]string{"http://localhost:3000"})
	app.Get("/api/topologia", authentication.require, h.get)
	app.Post("/api/enlaces", authentication.require, adminOnly, protectWrite, h.create)
	app.Delete("/api/enlaces/:id", authentication.require, adminOnly, protectWrite, h.remove)

	call := func(method, path, token, body string, csrfHeader bool) (int, string) {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if csrfHeader {
			request.Header.Set("X-CSRF-Protection", "1")
		}
		if token != "" {
			request.Header.Set("Cookie", sessionCookie+"="+token)
		}
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		return response.StatusCode, readBody(response.Body)
	}
	link := `{"extremos":[{"deviceId":1,"interfaz":"GigabitEthernet1"},{"nombre":"Host virbr0"}],"descripcion":"Gi1 hacia virbr0"}`

	if status, body := call("GET", "/api/topologia", "", "", false); status != 401 {
		t.Fatalf("sin sesión: %d %s", status, body)
	}
	if status, body := call("POST", "/api/enlaces", readerToken, link, true); status != 403 || !strings.Contains(body, "Solo un administrador puede hacer esto.") {
		t.Fatalf("lector: %d %s", status, body)
	}
	if status, body := call("POST", "/api/enlaces", adminToken, link, false); status != 403 || !strings.Contains(body, "CSRF") {
		t.Fatalf("sin CSRF: %d %s", status, body)
	}
	for _, invalid := range []string{
		`{"extremos":[{"nombre":"a"},{"nombre":"b"}]}`,
		`{"extremos":[{"deviceId":1,"interfaz":"Gi1"}]}`,
		`{"extremos":[{"deviceId":1,"interfaz":"Gi1","nombre":"x"},{"nombre":"b"}]}`,
		`{"extremos":`,
	} {
		if status, body := call("POST", "/api/enlaces", adminToken, invalid, true); status != 400 {
			t.Fatalf("%s: %d %s", invalid, status, body)
		}
	}
	if status, body := call("POST", "/api/enlaces", adminToken, `{"extremos":[{"deviceId":7,"interfaz":"Gi1"},{"nombre":"b"}]}`, true); status != 400 || !strings.Contains(body, "no existe") {
		t.Fatalf("dispositivo inexistente: %d %s", status, body)
	}

	status, body := call("POST", "/api/enlaces", adminToken, link, true)
	if status != 201 {
		t.Fatalf("alta: %d %s", status, body)
	}
	var created topology.LinkView
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Status != "up" || !created.Endpoints[1].External || created.Endpoints[1].Status != nil {
		t.Fatalf("enlace creado: %s", body)
	}
	if status, body := call("POST", "/api/enlaces", adminToken, `{"extremos":[{"nombre":"otro"},{"deviceId":1,"interfaz":"GigabitEthernet1"}]}`, true); status != 409 || !strings.Contains(body, "ya pertenece") {
		t.Fatalf("interfaz repetida: %d %s", status, body)
	}

	for _, token := range []string{adminToken, readerToken} {
		status, body := call("GET", "/api/topologia", token, "", false)
		if status != 200 || !strings.Contains(body, `"nodos":[{"id":1`) || !strings.Contains(body, `"interfaz":"GigabitEthernet1","estado":"up"`) {
			t.Fatalf("topología: %d %s", status, body)
		}
	}

	// La misma observación se vuelve vieja al reducir el intervalo efectivo.
	now = now.Add(10 * time.Second)
	settings.interval = time.Second
	if status, body := call("GET", "/api/topologia", readerToken, "", false); status != 200 ||
		!strings.Contains(body, `"interfaz":"GigabitEthernet1","estado":"desconocido"`) {
		t.Fatalf("topología con el intervalo nuevo: %d %s", status, body)
	}

	if status, body := call("DELETE", "/api/enlaces/1", readerToken, "", true); status != 403 {
		t.Fatalf("lector borrando: %d %s", status, body)
	}
	if status, body := call("DELETE", "/api/enlaces/cero", adminToken, "", true); status != 400 {
		t.Fatalf("id inválido: %d %s", status, body)
	}
	if status, _ := call("DELETE", "/api/enlaces/1", adminToken, "", true); status != 204 {
		t.Fatalf("borrado: %d", status)
	}
	if status, body := call("DELETE", "/api/enlaces/1", adminToken, "", true); status != 404 || !strings.Contains(body, "enlace no encontrado") {
		t.Fatalf("borrado repetido: %d %s", status, body)
	}
	if _, body := call("GET", "/api/topologia", readerToken, "", false); !strings.Contains(body, `"enlaces":[]`) {
		t.Fatalf("tras borrar: %s", body)
	}
}
