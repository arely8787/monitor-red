package storage

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/devices"
	api "monitor-red/backend/internal/http"
	"monitor-red/backend/internal/monitoring"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

type auditSessions struct {
	auth.Sessions
	items map[string]auth.Session
}

func (s *auditSessions) Get(_ context.Context, token string) (auth.Session, error) {
	session, ok := s.items[token]
	if !ok {
		return session, auth.ErrNoSession
	}
	return session, nil
}

type auditPage struct {
	Items      []audit.Entry `json:"items"`
	NextCursor *int64        `json:"nextCursor"`
}

func TestAuditAdministrativeRoutes(t *testing.T) {
	ctx := context.Background()
	pool := testDatabase(t)
	users := NewUserStore(pool)
	actor, err := users.Create(ctx, auth.User{Email: "actor@example.test", Name: "Nombre original", Roles: []string{auth.Admin}}, "test-bootstrap-hash", true)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := users.Create(ctx, auth.User{Email: "lector@example.test", Name: "Lector", Roles: []string{auth.Reader}}, "test-reader-hash", false)
	if err != nil {
		t.Fatal(err)
	}
	otherAdmin, err := users.Create(ctx, auth.User{Email: "otro@example.test", Name: "Otro admin", Roles: []string{auth.Admin}}, "test-admin-hash", false)
	if err != nil {
		t.Fatal(err)
	}
	sessions := &auditSessions{items: map[string]auth.Session{
		"actor":  {UserID: actor.ID, Version: actor.Version, Role: auth.Admin},
		"lector": {UserID: reader.ID, Version: reader.Version, Role: auth.Reader},
		"otro":   {UserID: otherAdmin.ID, Version: otherAdmin.Version, Role: auth.Admin},
	}}
	authentication, err := api.NewAuthentication(users, sessions, time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := devices.NewCredentialCipher(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	deviceStore := NewDeviceStore(pool, cipher)
	settings, err := NewMonitorSettingsStore(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	app := api.New(deviceStore, "http://localhost:3000", pool.Ping, authentication, nil, deviceStore, NewAlertStore(pool),
		NewTicketStore(pool), NewDashboardStore(pool), NewTopologyStore(pool), NewNotificationStore(pool),
		NewReportStore(pool), NewAuditStore(pool), settings, NewWhatsAppHistoryStore(pool))

	call := func(method, path, token, body string, wantStatus int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if method != "GET" {
			req.Header.Set("X-CSRF-Protection", "1")
		}
		if token != "" {
			req.Header.Set("Cookie", "monitor_red_session="+token)
		}
		// Las operaciones con bcrypt pueden superar el plazo de Fiber con -race.
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != wantStatus {
			t.Fatalf("%s %s: estado %d, se esperaba %d", method, path, resp.StatusCode, wantStatus)
		}
		return data
	}
	list := func(query, token string) auditPage {
		t.Helper()
		var page auditPage
		if err := json.Unmarshal(call("GET", "/api/auditoria"+query, token, "", 200), &page); err != nil {
			t.Fatal(err)
		}
		if page.Items == nil {
			t.Fatal("items debe ser un arreglo")
		}
		return page
	}
	responseID := func(data []byte) int64 {
		t.Helper()
		var item struct{ ID int64 }
		if err := json.Unmarshal(data, &item); err != nil || item.ID < 1 {
			t.Fatalf("no se obtuvo el ID de la respuesta: %v", err)
		}
		return item.ID
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}

	assertAuditJSON(t, call("GET", "/api/auditoria", "", "", 401), `{"message":"inicia sesión para continuar"}`)
	assertAuditJSON(t, call("GET", "/api/auditoria", "lector", "", 403), `{"message":"Solo un administrador puede hacer esto."}`)
	if page := list("", "actor"); len(page.Items) != 0 || page.NextCursor != nil {
		t.Fatal("la bitácora debe empezar vacía, incluido bootstrap-admin")
	}
	for _, query := range []string{"usuarioId=-1", "recurso=otro", "recursoId=1", "recurso=ticket&recursoId=0",
		"cursor=incorrecto", "limit=0", "limit=101", "limit=incorrecto"} {
		call("GET", "/api/auditoria?"+query, "actor", "", 400)
	}

	actorName := actor.Name
	run := func(method, path, body string, wantStatus int, action string, resourceID int64, detail string) int64 {
		t.Helper()
		// Una restricción de prueba falla en INSERT, después de ejecutar la escritura principal.
		before := auditDatabaseSnapshot(t, pool)
		prior := list("", "actor")
		exec("ALTER TABLE audit_log ADD CONSTRAINT audit_test_failure CHECK (false) NOT VALID")
		assertAuditJSON(t, call(method, path, "actor", body, 500), `{"message":"error interno del servidor"}`)
		exec("ALTER TABLE audit_log DROP CONSTRAINT audit_test_failure")
		if after := auditDatabaseSnapshot(t, pool); after != before {
			t.Fatalf("%s no revirtió todos sus efectos", action)
		}
		if after := list("", "actor"); !reflect.DeepEqual(after, prior) {
			t.Fatalf("%s dejó una entrada tras el fallo", action)
		}
		response := call(method, path, "actor", body, wantStatus)
		id := resourceID
		if wantStatus == 201 {
			id = responseID(response)
			if action == "ticket.comentar" {
				detail = fmt.Sprintf(detail, id)
			} else {
				resourceID = id
			}
		}
		page := list("", "actor")
		if len(page.Items) != len(prior.Items)+1 {
			t.Fatalf("%s debía generar una sola entrada", action)
		}
		entry := page.Items[0]
		resource, _, _ := strings.Cut(action, ".")
		if entry.Action != action || entry.Resource != resource || entry.ResourceID != resourceID ||
			entry.UserID != actor.ID || entry.UserName != actorName || entry.CreatedAt.Location() != time.UTC ||
			entry.CreatedAt.IsZero() {
			t.Fatalf("metadatos incorrectos en %s", action)
		}
		assertAuditJSON(t, entry.Detail, detail)
		return id
	}

	userID := run("POST", "/api/usuarios",
		`{"email":"NUEVO@example.test","nombre":" Nuevo ","roles":["lector"],"password":"fixture-password-uno","telefonoWhatsapp":"771 123 4567","usuarioId":100,"usuarioNombre":"suplantado"}`, 201,
		"usuario.crear", 0, `{"email":"nuevo@example.test","nombre":"Nuevo","roles":["lector"],"activo":true,"telefonoWhatsapp":"+52771****567","whatsappActivo":true}`)
	userPath := "/api/usuarios/" + strconv.FormatInt(userID, 10)
	actorPath := fmt.Sprintf("/api/usuarios/%d", actor.ID)
	run("PATCH", actorPath, `{"nombre":"Nombre posterior","email":"ACTOR@example.test"}`, 200, "usuario.editar", actor.ID,
		`{"email":"actor@example.test","cambios":{"nombre":{"antes":"Nombre original","despues":"Nombre posterior"}}}`)
	actorName = "Nombre posterior"
	// El teléfono se compara completo y se escribe enmascarado, aunque dos
	// números distintos se vean iguales al ocultarlos.
	run("PATCH", actorPath, `{"telefonoWhatsapp":"7711234567"}`, 200, "usuario.editar", actor.ID,
		`{"email":"actor@example.test","cambios":{"telefonoWhatsapp":{"antes":null,"despues":"+52771****567"}}}`)
	run("PATCH", "/api/auth/me", `{"telefonoWhatsapp":"+52 771 999 4567","whatsappActivo":true}`, 200, "usuario.editar", actor.ID,
		`{"email":"actor@example.test","cambios":{"telefonoWhatsapp":{"antes":"+52771****567","despues":"+52771****567"},"whatsappActivo":{"antes":false,"despues":true}}}`)
	var leaked int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE detalle::text ~ '1234567|9994567'`).Scan(&leaked); err != nil || leaked != 0 {
		t.Fatalf("la bitácora guardó un teléfono completo: %d, %v", leaked, err)
	}
	sessions.items["nuevo"] = auth.Session{UserID: userID, Version: 1, Role: auth.Reader}
	call("GET", "/api/auth/me", "nuevo", "", 200)
	run("PUT", userPath+"/password", `{"password":"fixture-password-dos"}`, 204,
		"usuario.cambiar_password", userID, `{"email":"nuevo@example.test"}`)
	call("GET", "/api/auth/me", "nuevo", "", 401)

	deviceBody := `{"nombre":"R1","ip":"router.example.test","tipo":"router","metodo":"restconf","comunidadSnmp":"fixture-snmp-secreto","restconf":{"username":"fixture-restconf-user","password":"fixture-restconf-password"}}`
	deviceID := run("POST", "/api/dispositivos", deviceBody, 201,
		"dispositivo.crear", 0, `{"nombre":"R1","ip":"router.example.test","tipo":"router","metodo":"restconf","ubicacion":"","fabricante":"","modelo":"","restconf":{"puerto":443,"tlsSinVerificar":false}}`)
	devicePath := fmt.Sprintf("/api/dispositivos/%d", deviceID)
	updatedDevice := `{"nombre":"R1","ip":"router.example.test","tipo":"router","metodo":"restconf","ubicacion":"Site B","restconf":{"password":"fixture-restconf-nueva"}}`
	run("PUT", devicePath, updatedDevice, 200, "dispositivo.editar", deviceID,
		`{"nombre":"R1","cambios":{"ubicacion":{"antes":"","despues":"Site B"}},"credencialesCambiadas":["password"]}`)

	var alertID int64
	if err := pool.QueryRow(ctx, `INSERT INTO alerts(device_id,dispositivo,tipo,severidad)
VALUES ($1,'R1','caida_disponibilidad','critico') RETURNING id`, deviceID).Scan(&alertID); err != nil {
		t.Fatal(err)
	}
	alertPath := fmt.Sprintf("/api/alertas/%d", alertID)
	run("PATCH", alertPath, `{"estado":"resuelta"}`, 200, "alerta.resolver", alertID, `{"dispositivo":"R1"}`)

	ticketID := run("POST", "/api/tickets", fmt.Sprintf(`{"titulo":" Revisar ","asignadoA":%d}`, reader.ID),
		201, "ticket.crear", 0, fmt.Sprintf(`{"titulo":"Revisar","prioridad":"Media","asignadoA":%d}`, reader.ID))
	ticketPath := fmt.Sprintf("/api/tickets/%d", ticketID)
	run("PATCH", ticketPath, fmt.Sprintf(`{"asignadoA":%d,"estado":"En progreso","titulo":"Revisar"}`, userID), 200,
		"ticket.editar", ticketID, fmt.Sprintf(`{"titulo":"Revisar","cambios":{"asignadoA":{"antes":%d,"despues":%d},"estado":{"antes":"Abierto","despues":"En progreso"}}}`, reader.ID, userID))
	run("POST", ticketPath+"/comentarios", `{"texto":"texto privado de prueba"}`, 201,
		"ticket.comentar", ticketID, `{"comentarioId":%d}`)

	linkBody := fmt.Sprintf(`{"extremos":[{"deviceId":%d,"interfaz":"Ethernet1"},{"nombre":"Host externo"}],"descripcion":"Puerto"}`, deviceID)
	// Un error al construir las observaciones tampoco debe dejar el enlace.
	exec(`INSERT INTO metric_samples(device_id,available,interfaces) VALUES ($1,true,'[false]')`, deviceID)
	beforeLink := auditDatabaseSnapshot(t, pool)
	call("POST", "/api/enlaces", "actor", linkBody, 500)
	if after := auditDatabaseSnapshot(t, pool); after != beforeLink {
		t.Fatal("falló el alta de enlace, pero cambió el estado de PostgreSQL")
	}
	exec(`DELETE FROM metric_samples WHERE device_id=$1`, deviceID)
	linkID := run("POST", "/api/enlaces", linkBody, 201, "enlace.crear", 0, linkBody)
	linkPath := fmt.Sprintf("/api/enlaces/%d", linkID)
	run("DELETE", linkPath, "", 204, "enlace.eliminar", linkID, linkBody)

	// Repeticiones, escrituras fallidas y lecturas dejan la bitácora igual.
	prior := list("", "actor")
	call("PATCH", actorPath, "actor", `{"nombre":"Nombre posterior"}`, 200)
	call("PUT", devicePath, "actor", updatedDevice, 200)
	call("PUT", devicePath, "actor", strings.Replace(updatedDevice, `"restconf":`, `"comunidadSnmp":"otra","restconf":`, 1), 200)
	call("PATCH", alertPath, "actor", `{"estado":"resuelta"}`, 200)
	call("PATCH", ticketPath, "actor", fmt.Sprintf(`{"asignadoA":%d}`, userID), 200)
	call("POST", "/api/dispositivos", "actor", deviceBody, 409)
	call("POST", "/api/tickets", "actor", `{"titulo":"Falla","asignadoA":999999}`, 400)
	call("POST", "/api/tickets/999999/comentarios", "actor", `{"texto":"texto privado"}`, 404)
	call("DELETE", linkPath, "", "", 401)
	call("DELETE", linkPath, "actor", "", 404)
	call("GET", ticketPath, "actor", "", 200)
	target, err := deviceStore.ProbeTarget(ctx, deviceID)
	if err != nil {
		t.Fatal(err)
	}
	at := target.UpdatedAt
	for _, available := range []bool{true, false, false, true} {
		at = at.Add(time.Second)
		diagnostic, state := "ok", "online"
		if !available {
			diagnostic, state = "timeout", "offline"
		}
		sample := monitoring.AvailabilitySample{DeviceID: deviceID, SampledAt: at, Available: &available, DiagnosticCode: &diagnostic}
		if err := deviceStore.RecordAvailability(ctx, target, sample, state, 2); err != nil {
			t.Fatal(err)
		}
	}
	var automatic bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM alerts a JOIN tickets t ON t.alert_id=a.id
WHERE a.device_id=$1 AND a.resolution_source='automatica')`, deviceID).Scan(&automatic); err != nil || !automatic {
		t.Fatalf("el monitoreo debía crear un ticket y resolver su alerta: %v", err)
	}
	if got := list("", "actor"); !reflect.DeepEqual(got, prior) {
		t.Fatal("se registró una acción excluida")
	}

	// Una cascada debe revertirse si falla la auditoría del dispositivo.
	exec(`INSERT INTO links(device_a_id,interface_a,external_b) VALUES ($1,'Ethernet2','Otro host')`, deviceID)
	exec(`INSERT INTO metric_samples(device_id,available) VALUES ($1,true)`, deviceID)
	run("DELETE", devicePath, "", 204, "dispositivo.eliminar", deviceID, `{"nombre":"R1","ip":"router.example.test"}`)
	call("GET", devicePath, "actor", "", 404)

	exec("DELETE FROM users WHERE id=$1", actor.ID)
	call("GET", "/api/auditoria", "actor", "", 401)
	query := fmt.Sprintf("?usuarioId=%d&recurso=dispositivo&recursoId=%d&limit=1", actor.ID, deviceID)
	for i, action := range []string{"dispositivo.eliminar", "dispositivo.editar", "dispositivo.crear"} {
		page := list(query, "otro")
		if len(page.Items) != 1 || page.Items[0].Action != action || page.Items[0].UserID != actor.ID ||
			page.Items[0].ResourceID != deviceID {
			t.Fatalf("página histórica %d incorrecta", i+1)
		}
		wantName := "Nombre posterior"
		if page.Items[0].UserName != wantName {
			t.Fatalf("se perdió el nombre histórico en la página %d", i+1)
		}
		if i == 2 {
			if page.NextCursor != nil {
				t.Fatal("la última página debe terminar con nextCursor=null")
			}
			break
		}
		if page.NextCursor == nil || *page.NextCursor != page.Items[0].ID {
			t.Fatal("cursor inválido")
		}
		query = fmt.Sprintf("?usuarioId=%d&recurso=dispositivo&recursoId=%d&limit=1&cursor=%d", actor.ID, deviceID, *page.NextCursor)
	}
	all := list(fmt.Sprintf("?usuarioId=%d", actor.ID), "otro")
	// 12 acciones originales más las 2 ediciones de teléfono de WhatsApp.
	if len(all.Items) != 14 || all.Items[13].UserName != "Nombre original" || all.Items[12].UserName != "Nombre original" {
		t.Fatal("se perdieron acciones o nombres históricos al borrar al actor")
	}
	if page := list("?recurso=enlace", "otro"); len(page.Items) != 2 {
		t.Fatal("el borrado en cascada generó auditoría individual o se perdió el historial de enlaces")
	}

	opaqueID := responseID(call("POST", "/api/dispositivos", "otro", deviceBody, 201))
	exec("UPDATE devices SET restconf_password_ciphertext=$2 WHERE id=$1", opaqueID, []byte("formato anterior de prueba"))
	opaquePath := fmt.Sprintf("/api/dispositivos/%d", opaqueID)
	call("PUT", opaquePath, "otro", deviceBody, 200)
	entry := list("?limit=1", "otro").Items[0]
	if entry.Action != "dispositivo.editar" || entry.ResourceID != opaqueID {
		t.Fatal("falta el historial del reemplazo de la credencial anterior")
	}
	assertAuditJSON(t, entry.Detail, `{"nombre":"R1","cambios":{},"credencialesCambiadas":["password"]}`)
	changedUser := strings.Replace(deviceBody, "fixture-restconf-user", "fixture-restconf-otro", 1)
	call("PUT", opaquePath, "otro", changedUser, 200)
	assertAuditJSON(t, list("?limit=1", "otro").Items[0].Detail,
		`{"nombre":"R1","cambios":{},"credencialesCambiadas":["usuario"]}`)

	exec(`INSERT INTO audit_log(user_id,user_name,accion,recurso,recurso_id,detalle)
SELECT $1,$2,'dispositivo.editar','dispositivo',$3,'{}' FROM generate_series(1,110)`, otherAdmin.ID, otherAdmin.Name, opaqueID)
	if page := list("", "otro"); len(page.Items) != 50 || page.NextCursor == nil {
		t.Fatal("el límite por defecto debe ser 50")
	}
	if page := list("?limit=100", "otro"); len(page.Items) != 100 || page.NextCursor == nil {
		t.Fatal("el límite máximo debe ser 100")
	}
	if page := list("?usuarioId=999999", "otro"); len(page.Items) != 0 || page.NextCursor != nil {
		t.Fatal("se esperaba una página vacía para un actor sin entradas")
	}
}

func assertAuditJSON(t *testing.T, data []byte, want string) {
	t.Helper()
	var gotJSON, wantJSON any
	if err := json.Unmarshal(data, &gotJSON); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &wantJSON); err != nil {
		t.Fatalf("expectativa JSON inválida: %v", err)
	}
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Fatalf("JSON distinto del esperado %s", want)
	}
}

func auditDatabaseSnapshot(t *testing.T, pool *pgxpool.Pool) [8]string {
	t.Helper()
	var snapshot [8]string
	tables := []string{"users", "devices", "alerts", "tickets", "ticket_comments", "notifications", "links", "metric_samples"}
	for i, table := range tables {
		// Comparar el estado completo sin sacar credenciales de PostgreSQL.
		query := "SELECT md5(COALESCE(jsonb_agg(to_jsonb(t) ORDER BY id)::text,'')) FROM " + table + " t"
		if err := pool.QueryRow(context.Background(), query).Scan(&snapshot[i]); err != nil {
			t.Fatal(err)
		}
	}
	return snapshot
}

func TestAuditMigrationUpAndDown(t *testing.T) {
	ctx := context.Background()
	pool := testDatabase(t)
	db := stdlib.OpenDB(*pool.Config().ConnConfig)
	defer db.Close()
	migrationFiles, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []int64{14, 15} {
		var move func(context.Context, int64) ([]*goose.MigrationResult, error)
		if version == 14 {
			move = provider.DownTo
		} else {
			move = provider.UpTo
		}
		if _, err := move(ctx, version); err != nil {
			t.Fatal(err)
		}
		var auditExists, devicesExist bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass('audit_log') IS NOT NULL,
to_regclass('devices') IS NOT NULL`).Scan(&auditExists, &devicesExist); err != nil {
			t.Fatal(err)
		}
		if auditExists != (version == 15) || !devicesExist {
			t.Fatalf("esquema inesperado en versión %d", version)
		}
	}
}

func TestAuditLoginRole(t *testing.T) {
	pool := testDatabase(t)
	seedUsers(t, pool)
	ctx := t.Context()
	if _, err := pool.Exec(ctx, "INSERT INTO user_roles VALUES (1,'operador')"); err != nil {
		t.Fatal(err)
	}
	store := NewUserStore(pool)
	u, err := store.Get(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	u.Role = auth.Operator
	if err := store.RecordLogin(ctx, u); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err = pool.QueryRow(ctx, `SELECT count(*)=1 FROM audit_log WHERE accion='usuario.login'
 AND user_id=1 AND recurso_id=1 AND detalle='{"rol":"operador"}'::jsonb`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("falta el rol elegido en bitácora: %v", err)
	}
}
