package http

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func TestCSRF(t *testing.T) {
	const trusted = "http://localhost:3000"
	app := fiber.New()
	app.Post("/", csrf([]string{trusted}), func(c fiber.Ctx) error { return c.SendStatus(204) })
	for _, tc := range []struct {
		name, origin, header string
		status               int
	}{
		{"trusted browser", trusted, "1", 204},
		{"non browser", "", "1", 204},
		{"untrusted origin", "https://example.test", "1", 403},
		{"opaque origin", "null", "1", 403},
		{"missing header", trusted, "", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("X-CSRF-Protection", tc.header)
			res, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tc.status)
			}
		})
	}
}

func TestSecureSessionCookie(t *testing.T) {
	authentication := Authentication{TTL: time.Hour, SecureCookie: true}
	app := fiber.New()
	app.Post("/", func(c fiber.Ctx) error {
		authentication.cookie(c, "fixture", 3600)
		return c.SendStatus(204)
	})
	res, err := app.Test(httptest.NewRequest("POST", "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	cookies := res.Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Path != "/" || cookies[0].MaxAge != 3600 {
		t.Fatal("missing secure session cookie attributes")
	}
}
