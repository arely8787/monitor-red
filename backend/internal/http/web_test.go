//go:build pulso_web

package http

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"
	"monitor-red/internal/web"
)

func TestWebPreservesBackendRoutes(t *testing.T) {
	reader, admin := strings.Repeat("B", 43), strings.Repeat("C", 43)
	authentication := &Authentication{
		Users: &memoryUsers{items: map[int64]auth.User{
			1: {ID: 1, Role: auth.Reader, Active: true},
			2: {ID: 2, Role: auth.Admin, Active: true},
		}},
		Sessions: &memorySessions{items: map[string]auth.Session{
			reader: {UserID: 1, Role: auth.Reader},
			admin:  {UserID: 2, Role: auth.Admin},
		}},
		TTL: time.Hour,
	}
	pingErr := error(nil)
	app := New(nil, "https://pulso.example.test", func(context.Context) error { return pingErr },
		authentication, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	web.Register(app)

	check := func(method, path, token string, status int, want string) {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		if token != "" {
			req.Header.Set("Cookie", sessionCookie+"="+token)
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") || string(body) != want {
			t.Fatalf("%s %s: estado %d, MIME %q, cuerpo %.200q", method, path, res.StatusCode, res.Header.Get("Content-Type"), body)
		}
	}

	check("GET", "/healthz", "", 200, `{"status":"ok"}`)
	check("GET", "/readyz", "", 200, `{"status":"ok"}`)
	pingErr = errors.New("dependencia no disponible")
	check("GET", "/readyz", "", 503, `{"status":"unavailable"}`)
	check("GET", "/healthz", "", 200, `{"status":"ok"}`)

	const notFound = `{"message":"recurso no encontrado"}`
	for _, route := range []string{
		"/api/no-existe", "/api-cualquier-cosa", "/API/no-existe",
		"/healthz/no-existe", "/readyz-extra", "/readyz/no-existe",
		"/assets", "/assets/", "/assets/faltante", "/faltante.js", "/.env",
		"/backend/.env", "/../go.mod", "/%2e%2e/go.mod", "/assets/%2e%2e/index.html",
	} {
		check("GET", route, "", 404, notFound)
	}
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		check(method, "/desconocida", "", 404, notFound)
	}
	check("GET", "/api/configuracion", "", 401, `{"message":"inicia sesión para continuar"}`)
	check("GET", "/api/configuracion", reader, 403, `{"message":"Solo un administrador puede hacer esto."}`)
	check("GET", "/api/configuracion", admin, 403, `{"message":"solicitud CSRF rechazada"}`)
}
