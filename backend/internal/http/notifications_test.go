package http

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/notifications"
)

// memoryInbox imita al repositorio: cada notificación pertenece a un usuario y
// las de otro usuario no existen para quien consulta.
type memoryInbox struct {
	owner map[int64]int64
	items map[int64]notifications.Notification
	query notifications.Query
}

func (m *memoryInbox) List(_ context.Context, query notifications.Query) ([]notifications.Notification, int, error) {
	m.query = query
	page, unread := []notifications.Notification{}, 0
	for id := int64(100); id > 0; id-- {
		item, ok := m.items[id]
		if !ok || m.owner[id] != query.UserID {
			continue
		}
		if !item.Read {
			unread++
		}
		if (query.Read == nil || *query.Read == item.Read) && (query.Cursor == nil || id < *query.Cursor) && len(page) < query.Limit {
			page = append(page, item)
		}
	}
	return page, unread, nil
}

func (m *memoryInbox) MarkRead(_ context.Context, userID, id int64) (notifications.Notification, error) {
	item, ok := m.items[id]
	if !ok || m.owner[id] != userID {
		return notifications.Notification{}, notifications.ErrNotFound
	}
	item.Read = true
	m.items[id] = item
	return item, nil
}

func (m *memoryInbox) MarkAllRead(_ context.Context, userID int64) error {
	for id, item := range m.items {
		if m.owner[id] == userID {
			item.Read = true
			m.items[id] = item
		}
	}
	return nil
}

const (
	adminToken  = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	readerToken = "RRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRRR"
)

func newInboxApp(t *testing.T) (*memoryInbox, func(method, path, token, body string, csrf bool) (int, map[string]json.RawMessage)) {
	t.Helper()
	opened, assigned := notifications.AlertOpened, notifications.TicketAssigned
	alertID, ticketID := int64(24), int64(31)
	created := time.Date(2026, 12, 4, 0, 58, 0, 0, time.UTC)
	inbox := &memoryInbox{
		// 1, 2 y 3 son del admin (1); 4 es del lector (2).
		owner: map[int64]int64{1: 1, 2: 1, 3: 1, 4: 2},
		items: map[int64]notifications.Notification{
			1: {ID: 1, Type: &opened, Title: "Alerta crítica: R1", AlertID: &alertID, TicketID: &ticketID, CreatedAt: created},
			2: {ID: 2, Type: &assigned, Title: "Ticket #31 asignado", Read: true, TicketID: &ticketID, CreatedAt: created},
			3: {ID: 3, Title: "Fila anterior a la migración", CreatedAt: created},
			4: {ID: 4, Type: &opened, Title: "Alerta crítica: R1", CreatedAt: created},
		},
	}
	users := &memoryUsers{items: map[int64]auth.User{
		1: {ID: 1, Name: "Admin", Role: auth.Admin, Active: true},
		2: {ID: 2, Name: "Lector", Role: auth.Reader, Active: true},
	}}
	sessions := &memorySessions{items: map[string]auth.Session{adminToken: {UserID: 1, Role: auth.Admin}, readerToken: {UserID: 2, Role: auth.Reader}}}
	authentication := &Authentication{Users: users, Sessions: sessions, TTL: time.Hour}
	origins := []string{"http://localhost:3000"}
	app := newApp(origins, func(context.Context) error { return nil })
	registerNotifications(app, authentication.require, csrf(origins), inbox)

	return inbox, func(method, path, token, body string, withCSRF bool) (int, map[string]json.RawMessage) {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		if withCSRF {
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
		var payload map[string]json.RawMessage
		_ = json.NewDecoder(response.Body).Decode(&payload)
		return response.StatusCode, payload
	}
}

func TestNotificationInboxIsPerUser(t *testing.T) {
	inbox, call := newInboxApp(t)

	status, page := call("GET", "/api/notificaciones?limit=2", adminToken, "", false)
	if status != 200 {
		t.Fatalf("estado = %d", status)
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(page["items"], &items); err != nil {
		t.Fatal(err)
	}
	if inbox.query.UserID != 1 || inbox.query.Limit != 3 {
		t.Fatalf("la consulta debe ser del usuario de la sesión y pedir limit+1: %+v", inbox.query)
	}
	if len(items) != 2 || string(items[0]["id"]) != "3" || string(items[1]["id"]) != "2" {
		t.Fatalf("orden o página incorrectos: %s", page["items"])
	}
	if string(page["nextCursor"]) != "2" || string(page["noLeidas"]) != "2" {
		t.Fatalf("nextCursor = %s, noLeidas = %s", page["nextCursor"], page["noLeidas"])
	}
	for _, key := range []string{"id", "tipo", "titulo", "mensaje", "leida", "alertId", "ticketId", "createdAt"} {
		if _, ok := items[1][key]; !ok {
			t.Errorf("falta %q en la notificación", key)
		}
	}
	if string(items[0]["tipo"]) != "null" || string(items[1]["createdAt"]) != `"2026-12-04T00:58:00Z"` {
		t.Fatalf("campos inesperados: %s", page["items"])
	}

	_, last := call("GET", "/api/notificaciones?cursor=2", adminToken, "", false)
	if string(last["nextCursor"]) != "null" || !strings.Contains(string(last["items"]), `"id":1`) {
		t.Fatalf("la última página debe traer la 1 y cerrar el cursor: %v", last)
	}

	// noLeidas no depende del filtro.
	_, read := call("GET", "/api/notificaciones?leida=true", adminToken, "", false)
	if inbox.query.Read == nil || !*inbox.query.Read || string(read["noLeidas"]) != "2" {
		t.Fatalf("filtro leida=true: %+v, noLeidas = %s", inbox.query, read["noLeidas"])
	}
	call("GET", "/api/notificaciones?leida=false", adminToken, "", false)
	if inbox.query.Read == nil || *inbox.query.Read {
		t.Fatalf("filtro leida=false: %+v", inbox.query)
	}

	_, reader := call("GET", "/api/notificaciones", readerToken, "", false)
	if string(reader["noLeidas"]) != "1" || !strings.Contains(string(reader["items"]), `"id":4`) || strings.Contains(string(reader["items"]), `"id":1`) {
		t.Fatalf("el lector solo debe ver su bandeja: %s", reader["items"])
	}
}

func TestNotificationListRejectsInvalidFilters(t *testing.T) {
	_, call := newInboxApp(t)
	for _, query := range []string{"leida=si", "leida=1", "limit=0", "limit=101", "limit=x", "cursor=0", "cursor=-3"} {
		if status, _ := call("GET", "/api/notificaciones?"+query, adminToken, "", false); status != 400 {
			t.Errorf("%s: estado = %d, se esperaba 400", query, status)
		}
	}
	if status, _ := call("GET", "/api/notificaciones", "", "", false); status != 401 {
		t.Errorf("sin sesión: estado = %d", status)
	}
}

func TestMarkNotificationRead(t *testing.T) {
	inbox, call := newInboxApp(t)

	status, body := call("PATCH", "/api/notificaciones/1", adminToken, `{"leida":true}`, true)
	if status != 200 || string(body["leida"]) != "true" || string(body["id"]) != "1" {
		t.Fatalf("estado = %d, cuerpo = %v", status, body)
	}
	if status, again := call("PATCH", "/api/notificaciones/1", adminToken, "{ \"leida\" : true }\n", true); status != 200 || string(again["leida"]) != "true" {
		t.Fatalf("repetir debe responder 200: %d", status)
	}

	// La del lector no existe para el admin, y al revés.
	status, body = call("PATCH", "/api/notificaciones/4", adminToken, `{"leida":true}`, true)
	if status != 404 || string(body["message"]) != `"notificación no encontrada"` {
		t.Fatalf("ajena: estado = %d, cuerpo = %v", status, body)
	}
	if inbox.items[4].Read {
		t.Fatal("no debe marcar la notificación de otro usuario")
	}
	if status, _ := call("PATCH", "/api/notificaciones/99", adminToken, `{"leida":true}`, true); status != 404 {
		t.Errorf("inexistente: estado = %d", status)
	}
	if status, _ := call("PATCH", "/api/notificaciones/4", readerToken, `{"leida":true}`, true); status != 200 {
		t.Errorf("el lector puede marcar las suyas: estado = %d", status)
	}

	for _, body := range []string{`{"leida":false}`, `{}`, `{"leida":"true"}`, `{"leida":null}`, `{"leida":true,"titulo":"x"}`, `[]`} {
		if status, _ := call("PATCH", "/api/notificaciones/2", adminToken, body, true); status != 400 {
			t.Errorf("cuerpo %s: estado = %d, se esperaba 400", body, status)
		}
	}
	if status, _ := call("PATCH", "/api/notificaciones/abc", adminToken, `{"leida":true}`, true); status != 400 {
		t.Errorf("ID inválido: estado = %d", status)
	}
	if status, _ := call("PATCH", "/api/notificaciones/3", adminToken, `{"leida":true}`, false); status != 403 {
		t.Errorf("sin CSRF: estado = %d", status)
	}
	if inbox.items[3].Read {
		t.Fatal("sin CSRF no debe marcar nada")
	}
}

func TestMarkNotificationReadRequiresJSON(t *testing.T) {
	_, call := newInboxApp(t)
	status, _ := call("PATCH", "/api/notificaciones/1", adminToken, "", true)
	if status != 415 {
		t.Fatalf("sin cuerpo JSON: estado = %d", status)
	}
}

func TestMarkAllNotificationsRead(t *testing.T) {
	inbox, call := newInboxApp(t)
	if status, _ := call("POST", "/api/notificaciones/leer-todas", adminToken, "", false); status != 403 {
		t.Fatalf("sin CSRF: estado = %d", status)
	}
	if status, _ := call("POST", "/api/notificaciones/leer-todas", adminToken, "", true); status != 204 {
		t.Fatalf("estado = %d", status)
	}
	for _, id := range []int64{1, 2, 3} {
		if !inbox.items[id].Read {
			t.Errorf("la %d debe quedar leída", id)
		}
	}
	if inbox.items[4].Read {
		t.Fatal("no debe tocar la bandeja de otro usuario")
	}
	if status, _ := call("POST", "/api/notificaciones/leer-todas", adminToken, "", true); status != 204 {
		t.Fatalf("sin pendientes también responde 204: %d", status)
	}
}
