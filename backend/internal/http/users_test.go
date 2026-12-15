package http

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
)

type memoryUsers struct {
	logins []auth.User
	items  map[int64]auth.User
	hash   string
	next   int64
}

func (m *memoryUsers) RecordLogin(_ context.Context, u auth.User) error {
	m.logins = append(m.logins, u)
	return nil
}
func withRoles(user auth.User) auth.User {
	if user.Roles == nil {
		user.Roles = []string{user.Role}
	}
	return user
}
func (m *memoryUsers) FindLogin(_ context.Context, email string) (auth.User, string, error) {
	for _, user := range m.items {
		if user.Email == email {
			return withRoles(user), m.hash, nil
		}
	}
	return auth.User{}, "", auth.ErrNotFound
}
func (m *memoryUsers) Get(_ context.Context, id int64) (auth.User, error) {
	user, ok := m.items[id]
	if !ok {
		return auth.User{}, auth.ErrNotFound
	}
	return withRoles(user), nil
}
func (m *memoryUsers) Assignable(context.Context) ([]auth.Assignee, error) {
	items := []auth.Assignee{}
	for _, u := range m.items {
		if u.Active {
			items = append(items, auth.Assignee{ID: u.ID, Name: u.Name})
		}
	}
	return items, nil
}

func (m *memoryUsers) List(_ context.Context, after int64, limit int) ([]auth.User, error) {
	list := make([]auth.User, 0)
	for id := after + 1; id < m.next && len(list) < limit; id++ {
		if user, ok := m.items[id]; ok {
			list = append(list, withRoles(user))
		}
	}
	return list, nil
}
func (m *memoryUsers) Create(_ context.Context, user auth.User, _ string, _ bool) (auth.User, error) {
	user.ID, user.Active, user.CreatedAt = m.next, true, time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	m.items[m.next], m.next = user, m.next+1
	return withRoles(user), nil
}
func (m *memoryUsers) Update(_ context.Context, id int64, changes auth.Changes, _ *string) (auth.User, error) {
	user, ok := m.items[id]
	if !ok {
		return auth.User{}, auth.ErrNotFound
	}
	if changes.Name != nil {
		user.Name = *changes.Name
	}
	if changes.Phone != nil {
		user.Phone = changes.Phone
	}
	if changes.WhatsApp != nil {
		user.WhatsApp = *changes.WhatsApp
	}
	if user.WhatsApp && user.Phone == nil {
		return auth.User{}, auth.ErrWhatsAppPhone
	}
	m.items[id] = user
	return withRoles(user), nil
}

type memorySessions struct {
	items    map[string]auth.Session
	pending  map[string]auth.Selection
	attempts int
}

func (m *memorySessions) CreateSelection(_ context.Context, s auth.Selection) (string, error) {
	token := rand.Text()
	if m.pending == nil {
		m.pending = make(map[string]auth.Selection)
	}
	m.pending[token] = s
	return token, nil
}
func (m *memorySessions) ConsumeSelection(_ context.Context, token string) (auth.Selection, error) {
	s, ok := m.pending[token]
	if !ok {
		return s, auth.ErrNoSession
	}
	delete(m.pending, token)
	return s, nil
}

func (m *memorySessions) AllowLogin(context.Context, string, string) (bool, error) {
	m.attempts++
	return true, nil
}
func (m *memorySessions) Create(_ context.Context, session auth.Session, _ time.Duration) (string, error) {
	token := strings.Repeat("A", 43)
	m.items[token] = session
	return token, nil
}
func (m *memorySessions) Get(_ context.Context, token string) (auth.Session, error) {
	session, ok := m.items[token]
	if !ok {
		return auth.Session{}, auth.ErrNoSession
	}
	return session, nil
}
func (m *memorySessions) Delete(_ context.Context, token string) error {
	delete(m.items, token)
	return nil
}

func TestProfileIncludesCreatedAt(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("contraseña-de-prueba"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	// La base de datos puede entregar la fecha en otra zona; storage la normaliza a UTC.
	created := time.Date(2026, 11, 27, 17, 20, 0, 0, time.UTC)
	users := &memoryUsers{hash: string(hash), next: 2, items: map[int64]auth.User{
		1: {ID: 1, Email: "admin@example.test", Name: "Admin", Role: auth.Admin, Active: true, CreatedAt: created},
	}}
	authentication := &Authentication{Users: users, Sessions: &memorySessions{items: map[string]auth.Session{}}, TTL: time.Hour, dummyHash: hash}
	app := newApp([]string{"http://localhost:3000"}, func(context.Context) error { return nil })
	app.Post("/api/auth/login", authentication.login)
	app.Get("/api/auth/me", authentication.require, me)
	group := app.Group("/api/usuarios", authentication.require, adminOnly)
	group.Get("/", authentication.listUsers)
	group.Get("/:id", authentication.getUser)
	group.Post("/", authentication.createUser)
	group.Patch("/:id", authentication.updateUser)

	var cookie string
	send := func(method, path, body string, want int) map[string]any {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if cookie != "" {
			request.Header.Set("Cookie", cookie)
		}
		// Las operaciones con bcrypt pueden superar el plazo de Fiber con -race.
		response, err := app.Test(request, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != want {
			t.Fatalf("%s %s: estado = %d, cuerpo: %s", method, path, response.StatusCode, readBody(response.Body))
		}
		if values := response.Header.Values(fiber.HeaderSetCookie); len(values) > 0 {
			cookie = strings.SplitN(values[0], ";", 2)[0]
		}
		var result map[string]any
		if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	checkProfile := func(route string, profile any, want string) {
		t.Helper()
		fields, ok := profile.(map[string]any)
		if !ok {
			t.Fatalf("%s: perfil inválido %#v", route, profile)
		}
		for _, key := range []string{"id", "email", "nombre", "roles", "activo", "createdAt", "telefonoWhatsapp", "whatsappActivo"} {
			if _, exists := fields[key]; !exists {
				t.Errorf("%s: falta %q", route, key)
			}
		}
		if route == "login" || route == "me" {
			if _, ok := fields["rol"]; !ok {
				t.Fatal("falta el rol activo")
			}
			delete(fields, "rol")
		}
		if len(fields) != 8 {
			t.Errorf("%s: el perfil debe tener 8 campos, tiene %v", route, fields)
		}
		if fields["createdAt"] != want {
			t.Errorf("%s: createdAt = %#v, se esperaba %q", route, fields["createdAt"], want)
		}
	}

	const adminCreated = "2026-11-27T17:20:00Z"
	checkProfile("login", send("POST", "/api/auth/login", `{"email":"admin@example.test","password":"contraseña-de-prueba"}`, 200), adminCreated)
	checkProfile("me", send("GET", "/api/auth/me", "", 200), adminCreated)
	checkProfile("detalle", send("GET", "/api/usuarios/1", "", 200), adminCreated)
	checkProfile("lista", send("GET", "/api/usuarios", "", 200)["items"].([]any)[0], adminCreated)
	checkProfile("alta", send("POST", "/api/usuarios", `{"email":"lector@example.test","nombre":"Lector","roles":["lector"],"password":"otra-contraseña-larga","telefonoWhatsapp":"7711234567"}`, 201), "2026-12-03T10:00:00Z")
	checkProfile("edición", send("PATCH", "/api/usuarios/1", `{"nombre":"Admin 2"}`, 200), adminCreated)
}
