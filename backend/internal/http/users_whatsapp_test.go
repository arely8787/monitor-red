package http

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/auth"

	"github.com/gofiber/fiber/v3"
)

// whatsAppApp monta las rutas de usuarios y perfil con el CSRF real. Las
// sesiones "admin" y "lector" ya existen.
func whatsAppApp(t *testing.T) (*fiber.App, *memoryUsers) {
	t.Helper()
	users := &memoryUsers{next: 3, items: map[int64]auth.User{
		1: {ID: 1, Email: "admin@example.test", Name: "Admin", Role: auth.Admin, Active: true, Version: 1},
		2: {ID: 2, Email: "lector@example.test", Name: "Lector", Role: auth.Reader, Active: true, Version: 1},
	}}
	sessions := &memorySessions{items: map[string]auth.Session{
		"admin":  {UserID: 1, Version: 1, Role: auth.Admin},
		"lector": {UserID: 2, Version: 1, Role: auth.Reader},
	}}
	authentication := &Authentication{Users: users, Sessions: sessions, TTL: time.Hour}
	origins := []string{"http://localhost:3000"}
	app := newApp(origins, func(context.Context) error { return nil })
	protect := csrf(origins)
	app.Get("/api/auth/me", authentication.require, me)
	app.Patch("/api/auth/me", authentication.require, protect, authentication.updateMe)
	group := app.Group("/api/usuarios", authentication.require, adminOnly)
	group.Post("/", protect, authentication.createUser)
	group.Patch("/:id", protect, authentication.updateUser)
	return app, users
}

func callAs(t *testing.T, app *fiber.App, method, path, session, body string, csrfHeader bool) (int, map[string]any) {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Cookie", sessionCookie+"="+session)
	if csrfHeader {
		request.Header.Set("X-CSRF-Protection", "1")
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]any
	_ = json.NewDecoder(response.Body).Decode(&result)
	return response.StatusCode, result
}

func TestCreateUserRequiresWhatsAppPhone(t *testing.T) {
	app, users := whatsAppApp(t)
	base := `"email":"nuevo@example.test","nombre":"Nuevo","roles":["lector"],"password":"contraseña-larga-de-prueba"`
	for name, body := range map[string]string{
		"sin teléfono":  `{` + base + `}`,
		"vacío":         `{` + base + `,"telefonoWhatsapp":""}`,
		"con letras":    `{` + base + `,"telefonoWhatsapp":"77112345ab"}`,
		"nueve dígitos": `{` + base + `,"telefonoWhatsapp":"771123456"}`,
		"tipo inválido": `{` + base + `,"telefonoWhatsapp":7711234567}`,
	} {
		if status, result := callAs(t, app, "POST", "/api/usuarios", "admin", body, true); status != 400 {
			t.Errorf("%s: estado %d, %v", name, status, result)
		}
	}
	if len(users.items) != 2 {
		t.Fatalf("se creó un usuario con datos inválidos: %v", users.items)
	}

	status, created := callAs(t, app, "POST", "/api/usuarios", "admin", `{`+base+`,"telefonoWhatsapp":"771 123 4567"}`, true)
	if status != 201 || created["telefonoWhatsapp"] != "+527711234567" || created["whatsappActivo"] != true {
		t.Fatalf("alta: %d %v", status, created)
	}
	status, created = callAs(t, app, "POST", "/api/usuarios", "admin",
		`{"email":"otro@example.test","nombre":"Otro","roles":["lector"],"password":"contraseña-larga-de-prueba","telefonoWhatsapp":"+14155550123","whatsappActivo":false}`, true)
	if status != 201 || created["telefonoWhatsapp"] != "+14155550123" || created["whatsappActivo"] != false {
		t.Fatalf("alta sin avisos: %d %v", status, created)
	}
	if status, _ := callAs(t, app, "POST", "/api/usuarios", "lector", `{`+base+`,"telefonoWhatsapp":"7711234567"}`, true); status != 403 {
		t.Fatalf("el lector dio de alta un usuario: %d", status)
	}
}

func TestAdminEditsWhatsAppPhone(t *testing.T) {
	app, _ := whatsAppApp(t)
	if status, result := callAs(t, app, "PATCH", "/api/usuarios/2", "admin", `{"telefonoWhatsapp":"+52 771 123 4567"}`, true); status != 200 || result["telefonoWhatsapp"] != "+527711234567" {
		t.Fatalf("edición: %d %v", status, result)
	}
	for name, body := range map[string]string{
		"vacío":  `{"telefonoWhatsapp":""}`,
		"letras": `{"telefonoWhatsapp":"abc"}`,
	} {
		if status, _ := callAs(t, app, "PATCH", "/api/usuarios/2", "admin", body, true); status != 400 {
			t.Errorf("%s: estado %d", name, status)
		}
	}
}

func TestUpdateOwnWhatsApp(t *testing.T) {
	app, users := whatsAppApp(t)

	// Sin teléfono no se puede activar.
	if status, result := callAs(t, app, "PATCH", "/api/auth/me", "lector", `{"whatsappActivo":true}`, true); status != 400 ||
		!strings.Contains(result["message"].(string), "registra un número") {
		t.Fatalf("activar sin teléfono: %d %v", status, result)
	}
	status, result := callAs(t, app, "PATCH", "/api/auth/me", "lector", `{"telefonoWhatsapp":"7711234567","whatsappActivo":true}`, true)
	if status != 200 || result["telefonoWhatsapp"] != "+527711234567" || result["whatsappActivo"] != true || result["id"] != float64(2) {
		t.Fatalf("lector edita su teléfono: %d %v", status, result)
	}
	if status, result := callAs(t, app, "PATCH", "/api/auth/me", "lector", `{"whatsappActivo":false}`, true); status != 200 || result["whatsappActivo"] != false {
		t.Fatalf("lector apaga los avisos: %d %v", status, result)
	}
	if status, result := callAs(t, app, "GET", "/api/auth/me", "lector", "", false); status != 200 || result["telefonoWhatsapp"] != "+527711234567" {
		t.Fatalf("GET /api/auth/me: %d %v", status, result)
	}

	for name, body := range map[string]string{
		"rol":            `{"rol":"admin"}`,
		"rol y teléfono": `{"telefonoWhatsapp":"7711234567","rol":"admin"}`,
		"activo":         `{"activo":false}`,
		"email":          `{"email":"otro@example.test"}`,
		"vacío":          `{}`,
		"teléfono null":  `{"telefonoWhatsapp":null}`,
		"teléfono vacío": `{"telefonoWhatsapp":""}`,
		"teléfono malo":  `{"telefonoWhatsapp":"+52771abc4567"}`,
		"activo texto":   `{"whatsappActivo":"si"}`,
		"no es objeto":   `[1]`,
	} {
		if status, result := callAs(t, app, "PATCH", "/api/auth/me", "lector", body, true); status != 400 {
			t.Errorf("%s: estado %d, %v", name, status, result)
		}
	}
	if lector := users.items[2]; lector.Role != auth.Reader || lector.Email != "lector@example.test" || *lector.Phone != "+527711234567" {
		t.Fatalf("un cambio rechazado modificó al usuario: %+v", lector)
	}

	if status, _ := callAs(t, app, "PATCH", "/api/auth/me", "lector", `{"whatsappActivo":true}`, false); status != 403 {
		t.Fatalf("sin cabecera anti-CSRF: %d", status)
	}
	if status, _ := callAs(t, app, "PATCH", "/api/auth/me", "nadie", `{"whatsappActivo":true}`, true); status != 401 {
		t.Fatalf("sin sesión: %d", status)
	}
}
