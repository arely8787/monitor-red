package http

import (
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"monitor-red/backend/internal/auth"
)

func TestLoginRoles(t *testing.T) {
	password := rand.Text()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, role string
		status     int
	}{
		{"un rol", "lector", 200}, {"varios sin elegir", "", 200}, {"elección válida", "lector", 200},
		{"rol ajeno", "operador", 403}, {"vencido", "lector", 401}, {"inválido", "lector", 401},
		{"versión modificada", "lector", 401}, {"inactivo", "lector", 401}, {"contraseña incorrecta", "", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := auth.User{ID: 7, Version: 3, Email: "login@example.test", Role: auth.Admin, Roles: []string{auth.Admin, auth.Reader}, Active: true}
			if tc.name == "un rol" {
				u.Role = auth.Reader
				u.Roles = []string{auth.Reader}
			}
			users := &memoryUsers{items: map[int64]auth.User{7: u}, hash: string(hash)}
			sessions := &memorySessions{items: map[string]auth.Session{}}
			a := &Authentication{Users: users, Sessions: sessions, TTL: time.Hour, dummyHash: hash}
			app := New(nil, "http://localhost:3000", nil, a, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			var cookie string
			send := func(method, path, body string, status int) map[string]any {
				t.Helper()
				req := httptest.NewRequest(method, path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-CSRF-Protection", "1")
				if cookie != "" {
					req.Header.Set("Cookie", cookie)
				}
				res, err := app.Test(req)
				if err != nil {
					t.Fatal(err)
				}
				defer res.Body.Close()
				if res.StatusCode != status {
					t.Fatalf("%s: %d, esperado %d", path, res.StatusCode, status)
				}
				if c := res.Header.Get("Set-Cookie"); c != "" {
					if status != 200 || method != "POST" {
						t.Fatal("cookie inesperada")
					}
					cookie = strings.SplitN(c, ";", 2)[0]
				}
				var result map[string]any
				if status == 200 {
					if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
						t.Fatal(err)
					}
				}
				return result
			}
			checkEmpty := func() {
				t.Helper()
				if cookie != "" || len(sessions.items) != 0 || len(users.logins) != 0 {
					t.Fatal("sesión o bitácora antes de completar el acceso")
				}
			}
			defer func() {
				if sessions.attempts != 1 {
					t.Errorf("intentos: %d", sessions.attempts)
				}
			}()
			pass, status := password, 200
			if tc.name == "contraseña incorrecta" {
				pass = rand.Text()
				status = 401
			}
			result := send("POST", "/api/auth/login", `{"email":"login@example.test","password":"`+pass+`","rol":"admin"}`, status)
			if status == 401 {
				checkEmpty()
				if len(sessions.pending) != 0 {
					t.Fatal("token con contraseña incorrecta")
				}
				return
			}
			if len(u.Roles) > 1 {
				checkEmpty()
				token, _ := result["tokenSeleccion"].(string)
				roles, _ := json.Marshal(result["roles"])
				if len(result) != 3 || result["seleccionarRol"] != true || string(roles) != `["admin","lector"]` || sessions.pending[token].UserID != 7 {
					t.Fatal("selección incorrecta")
				}
				if tc.role == "" {
					return
				}
				switch tc.name {
				case "vencido":
					delete(sessions.pending, token)
				case "inválido":
					token = rand.Text()
				case "versión modificada":
					u.Version++
					users.items[u.ID] = u
				case "inactivo":
					u.Active = false
					users.items[u.ID] = u
				}
				body := `{"tokenSeleccion":"` + token + `","rol":"` + tc.role + `","userId":99}`
				result = send("POST", "/api/auth/login/rol", body, tc.status)
				send("POST", "/api/auth/login/rol", body, 401)
				if tc.status != 200 {
					checkEmpty()
					return
				}
			}
			if cookie == "" || len(sessions.items) != 1 || len(sessions.pending) != 0 || result["rol"] != tc.role || len(users.logins) != 1 || users.logins[0].Role != tc.role {
				t.Fatal("sesión o auditoría incorrecta")
			}
			profile := send("GET", "/api/auth/me", "", 200)
			if profile["rol"] != tc.role || profile["id"] != float64(7) || len(profile["roles"].([]any)) != len(u.Roles) {
				t.Fatal("perfil incorrecto")
			}
			send("GET", "/api/usuarios", "", 403)
			if len(u.Roles) > 1 {
				updated := send("PATCH", "/api/auth/me", `{"whatsappActivo":false}`, 200)
				if updated["rol"] != tc.role {
					t.Fatal("cambió el rol en el perfil")
				}
				u.Roles = []string{auth.Admin}
				users.items[u.ID] = u
				send("GET", "/api/auth/me", "", 401)
			}
		})
	}
}
