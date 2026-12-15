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

func TestReaderGetsSpanishForbidden(t *testing.T) {
	users := &memoryUsers{next: 2, items: map[int64]auth.User{
		1: {ID: 1, Email: "lector@example.test", Name: "Lector", Role: auth.Reader, Active: true},
	}}
	token := strings.Repeat("B", 43)
	sessions := &memorySessions{items: map[string]auth.Session{token: {UserID: 1, Role: auth.Reader}}}
	authentication := &Authentication{Users: users, Sessions: sessions, TTL: time.Hour}
	app := newApp([]string{"http://localhost:3000"}, func(context.Context) error { return nil })
	app.Patch("/api/alertas/:id", authentication.require, adminOnly, alertHandler{repository: &alertListFixture{}}.resolve)

	request := httptest.NewRequest("PATCH", "/api/alertas/1", strings.NewReader(`{"estado":"resuelta"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-CSRF-Protection", "1")
	request.Header.Set("Cookie", sessionCookie+"="+token)
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var payload map[string]string
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 403 || payload["message"] != "Solo un administrador puede hacer esto." {
		t.Fatalf("estado = %d, cuerpo = %v", response.StatusCode, payload)
	}
}

func TestGenericErrorsAreInSpanish(t *testing.T) {
	authentication := &Authentication{Users: &memoryUsers{items: map[int64]auth.User{}}, Sessions: &memorySessions{items: map[string]auth.Session{}}, TTL: time.Hour}
	app := newApp([]string{"http://localhost:3000"}, func(context.Context) error { return nil })
	app.Get("/api/auth/me", authentication.require, me)
	app.Post("/api/auth/login", authentication.login)
	app.Get("/fallo", func(fiber.Ctx) error { return fiber.ErrServiceUnavailable })
	app.Get("/panico", func(fiber.Ctx) error { panic("prueba") })
	app.Get("/propio", func(fiber.Ctx) error { return fiber.NewError(fiber.StatusBadRequest, "severidad inválida") })
	app.Get("/alerta", func(fiber.Ctx) error { return alerts.ErrNotFound })

	cases := []struct {
		name, method, path, contentType string
		status                          int
		message                         string
	}{
		{"sin sesión", "GET", "/api/auth/me", "", 401, "inicia sesión para continuar"},
		{"ruta inexistente", "GET", "/api/no-existe", "", 404, "recurso no encontrado"},
		{"método no permitido", "DELETE", "/api/auth/me", "", 405, "método no permitido"},
		{"tipo de contenido", "POST", "/api/auth/login", "text/plain", 415, "el cuerpo debe enviarse como application/json"},
		{"servicio no disponible", "GET", "/fallo", "", 503, "servicio no disponible temporalmente"},
		{"pánico", "GET", "/panico", "", 500, "error interno del servidor"},
		{"mensaje propio", "GET", "/propio", "", 400, "severidad inválida"},
		{"error de dominio", "GET", "/alerta", "", 404, "alerta no encontrada"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader("{}"))
			if tc.contentType != "" {
				request.Header.Set("Content-Type", tc.contentType)
			}
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			var payload map[string]string
			if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tc.status || payload["message"] != tc.message {
				t.Fatalf("estado = %d, cuerpo = %v; se esperaba %d %q", response.StatusCode, payload, tc.status, tc.message)
			}
		})
	}
}
