package http

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/devices"

	"github.com/gofiber/fiber/v3"
)

func TestProtectedRoutesByActiveRole(t *testing.T) {
	// Cada columna indica si la petición debe llegar al manejador final.
	type grants struct{ admin, operator, reader bool }
	all, ops, admin := grants{true, true, true}, grants{true, true, false}, grants{true, false, false}
	matrix := map[string]grants{
		"GET /auth/me":                          all,
		"PATCH /auth/me":                        all,
		"POST /auth/logout":                     all,
		"GET /usuarios":                         admin,
		"GET /usuarios/asignables":              ops,
		"GET /usuarios/:id":                     admin,
		"POST /usuarios":                        admin,
		"PATCH /usuarios/:id":                   admin,
		"PUT /usuarios/:id/password":            admin,
		"GET /dashboard":                        all,
		"GET /reportes":                         all,
		"GET /auditoria":                        admin,
		"GET /configuracion":                    admin,
		"PATCH /configuracion":                  admin,
		"GET /topologia":                        all,
		"POST /enlaces":                         admin,
		"DELETE /enlaces/:id":                   admin,
		"GET /notificaciones":                   all,
		"POST /notificaciones/leer-todas":       all,
		"PATCH /notificaciones/:id":             all,
		"GET /notificaciones-whatsapp":          all,
		"POST /notificaciones-whatsapp/prueba":  all,
		"GET /notificaciones-whatsapp/:id":      all,
		"PATCH /notificaciones-whatsapp/:id":    all,
		"DELETE /notificaciones-whatsapp/:id":   admin,
		"GET /configuracion/whatsapp":           admin,
		"PATCH /configuracion/whatsapp":         admin,
		"GET /dispositivos":                     all,
		"GET /dispositivos/:id":                 all,
		"GET /dispositivos/:id/estado":          all,
		"GET /dispositivos/:id/metricas/ultima": all,
		"GET /dispositivos/:id/metricas":        all,
		"POST /dispositivos":                    admin,
		"PUT /dispositivos/:id":                 admin,
		"DELETE /dispositivos/:id":              admin,
		"POST /dispositivos/:id/conectividad":   ops,
		"GET /alertas":                          all,
		"GET /alertas/activas":                  all,
		"GET /alertas/:id":                      all,
		"PATCH /alertas/:id":                    ops,
		"GET /tickets":                          all,
		"GET /tickets/:id":                      all,
		"POST /tickets":                         ops,
		"PATCH /tickets/:id":                    ops,
		"GET /tickets/:id/comentarios":          all,
		"POST /tickets/:id/comentarios":         ops,
	}
	roles := []string{auth.Admin, auth.Operator, auth.Reader}
	users := &memoryUsers{items: map[int64]auth.User{1: {ID: 1, Active: true, Role: auth.Admin, Roles: roles}}}
	sessions := &memorySessions{items: map[string]auth.Session{}}
	for _, role := range roles {
		sessions.items[role] = auth.Session{UserID: 1, Role: role}
	}
	a := &Authentication{Users: users, Sessions: sessions}
	app := New(nil, "http://localhost:3000", nil, a, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	// Conserva los middleware reales y sustituye únicamente la operación final
	// para evitar efectos secundarios y distinguir un permiso de un error de datos.
	seen := map[string]bool{}
	for _, route := range app.GetRoutes(true) {
		if route.Method == "HEAD" || !strings.HasPrefix(route.Path, "/api/") || route.Path == "/api/auth/login" || route.Path == "/api/auth/login/rol" {
			continue
		}
		key := route.Method + " " + strings.TrimSuffix(strings.TrimPrefix(route.Path, "/api"), "/")
		if _, ok := matrix[key]; !ok {
			t.Fatalf("ruta sin expectativas: %s", key)
		}
		seen[key] = true
		route.Handlers[len(route.Handlers)-1] = func(c fiber.Ctx) error {
			c.Set("X-Test-Route", key)
			return c.SendStatus(204)
		}
	}
	for key, g := range matrix {
		if !seen[key] {
			t.Errorf("falta ruta %s", key)
			continue
		}
		method, path, _ := strings.Cut(key, " ")
		for role, allowed := range map[string]bool{auth.Admin: g.admin, auth.Operator: g.operator, auth.Reader: g.reader, "": false} {
			t.Run(key+"/"+role, func(t *testing.T) {
				req := httptest.NewRequest(method, "/api"+strings.ReplaceAll(path, ":id", "1"), nil)
				req.Header.Set("X-CSRF-Protection", "1")
				if role != "" {
					req.Header.Set("Cookie", sessionCookie+"="+role)
				}
				res, err := app.Test(req)
				if err != nil {
					t.Fatal(err)
				}
				defer res.Body.Close()
				want := 403
				if role == "" {
					want = 401
				} else if allowed {
					want = 204
				}
				if res.StatusCode != want {
					t.Fatalf("estado %d, esperado %d", res.StatusCode, want)
				}
				if allowed && res.Header.Get("X-Test-Route") != key {
					t.Fatal("se ejecutó otra ruta")
				}
				if want == 403 {
					var body struct{ Message string }
					if err := json.NewDecoder(res.Body).Decode(&body); err != nil || (body.Message != "Solo un administrador puede hacer esto." && body.Message != "Tu rol activo no permite esta acción.") {
						t.Fatal("falta mensaje de permiso en español")
					}
				}
			})
		}
	}
}

func TestRESTCONFUsernameByRole(t *testing.T) {
	for _, role := range []string{auth.Admin, auth.Operator, auth.Reader} {
		app := fiber.New()
		app.Get("/", asUser(auth.User{Role: role}), func(c fiber.Ctx) error {
			d := devices.Device{RESTCONF: &devices.RESTCONF{Username: "fixture"}}
			hideRESTCONFUsername(c, &d)
			return c.SendString(d.RESTCONF.Username)
		})
		res, err := app.Test(httptest.NewRequest("GET", "/", nil))
		if err != nil {
			t.Fatal(err)
		}
		got := readBody(res.Body)
		res.Body.Close()
		if (got == "fixture") != (role == auth.Admin) {
			t.Errorf("usuario RESTCONF para %s: %q", role, got)
		}
	}
}
