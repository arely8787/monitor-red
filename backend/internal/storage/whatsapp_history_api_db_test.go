package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/auth"
	api "monitor-red/backend/internal/http"
	"monitor-red/backend/internal/whatsapp"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

type waAPI struct {
	t    *testing.T
	pool *pgxpool.Pool
	app  *fiber.App
}

// newWhatsAppAPI monta la API real con el admin (1) y el lector (2), los dos con WhatsApp.
func newWhatsAppAPI(t *testing.T) *waAPI {
	t.Helper()
	pool := testDatabase(t)
	seedWhatsAppUsers(t, pool)
	users := NewUserStore(pool)
	items := map[string]auth.Session{}
	for token, id := range map[string]int64{"admin": 1, "lector": 2} {
		user, err := users.Get(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		items[token] = auth.Session{UserID: id, Version: user.Version, Role: user.Role}
	}
	authentication, err := api.NewAuthentication(users, &auditSessions{items: items}, time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	return &waAPI{t: t, pool: pool, app: api.New(nil, "http://localhost:3000", pool.Ping, authentication, nil, nil, nil, nil, nil, nil, nil, nil,
		NewAuditStore(pool), nil, NewWhatsAppHistoryStore(pool))}
}

func (a *waAPI) send(method, path, token, body string, csrf bool) (int, string) {
	a.t.Helper()
	req := httptest.NewRequest(method, "/api/notificaciones-whatsapp"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf {
		req.Header.Set("X-CSRF-Protection", "1")
	}
	if token != "" {
		req.Header.Set("Cookie", "monitor_red_session="+token)
	}
	resp, err := a.app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		a.t.Fatal(err)
	}
	return resp.StatusCode, string(data)
}

func (a *waAPI) want(status int, method, path, token, body string) string {
	a.t.Helper()
	got, data := a.send(method, path, token, body, method != "GET")
	if got != status {
		a.t.Fatalf("%s %s (%s) %s: estado %d, se esperaba %d: %s", method, path, token, body, got, status, data)
	}
	return data
}

func (a *waAPI) ids(query, token string) []int64 {
	a.t.Helper()
	var page struct {
		Items []struct{ ID int64 } `json:"items"`
	}
	if err := json.Unmarshal([]byte(a.want(200, "GET", query, token, "")), &page); err != nil || page.Items == nil {
		a.t.Fatalf("página inválida: %v", err)
	}
	ids := []int64{}
	for _, item := range page.Items {
		ids = append(ids, item.ID)
	}
	return ids
}

func (a *waAPI) audit() []audit.Entry {
	a.t.Helper()
	entries, err := NewAuditStore(a.pool).List(context.Background(), audit.Query{Resource: "notificacion_whatsapp", Limit: 100})
	if err != nil {
		a.t.Fatal(err)
	}
	return entries
}

// seedHistory: 1 y 2 son la apertura en R1 (admin y lector), 3 y 4 la de R2, 5
// es de un usuario eliminado.
func (a *waAPI) seedHistory() (r1, r2 int64) {
	a.t.Helper()
	first, second := newDeviceRecorder(a.t, a.pool, "R1"), newDeviceRecorder(a.t, a.pool, "R2")
	first.outage()
	second.outage()
	for _, sql := range []string{
		`INSERT INTO notificaciones_whatsapp(telefono,nivel,descripcion,recomendacion,mensaje) VALUES ('+527710000009','bajo','d','r','m')`,
		`UPDATE notificaciones_whatsapp SET creado_en='2026-12-01T10:00:00Z' WHERE id=1`,
		`UPDATE notificaciones_whatsapp SET creado_en='2026-12-02T10:00:00Z',estado_envio='enviado',enviado_en=now(),id_externo='wamid.1' WHERE id=2`,
		`UPDATE notificaciones_whatsapp SET creado_en='2026-12-03T10:00:00Z',estado_envio='fallido',ultimo_error='token vencido' WHERE id=3`,
		`UPDATE notificaciones_whatsapp SET creado_en='2026-12-04T10:00:00Z',estado_atencion='atendida' WHERE id=4`,
		`UPDATE notificaciones_whatsapp SET creado_en='2026-12-05T10:00:00Z' WHERE id=5`,
	} {
		if _, err := a.pool.Exec(context.Background(), sql); err != nil {
			a.t.Fatal(err)
		}
	}
	return first.target.DeviceID, second.target.DeviceID
}

func TestWhatsAppHistoryList(t *testing.T) {
	a := newWhatsAppAPI(t)
	if got := a.ids("", "admin"); len(got) != 0 {
		t.Fatalf("historial vacío: %v", got)
	}
	r1, _ := a.seedHistory()
	from, to := url.QueryEscape("2026-12-02T10:00:00Z"), url.QueryEscape("2026-12-03T04:00:00-06:00")
	for _, tc := range []struct {
		query, token string
		want         []int64
	}{
		{"", "admin", []int64{5, 4, 3, 2, 1}},
		{"", "lector", []int64{4, 2}},
		{"?usuarioId=1", "lector", []int64{}}, // el filtro no amplía lo que ve
		{"?usuarioId=2", "lector", []int64{4, 2}},
		{"?usuarioId=1", "admin", []int64{3, 1}},
		{fmt.Sprintf("?deviceId=%d", r1), "admin", []int64{2, 1}},
		{fmt.Sprintf("?deviceId=%d", r1), "lector", []int64{2}},
		{"?desde=" + from + "&hasta=" + to, "admin", []int64{3, 2}}, // extremos incluidos
		{"?nivel=critico", "admin", []int64{4, 3, 2, 1}},
		{"?nivel=estable", "admin", []int64{}},
		{"?estadoEnvio=fallido", "admin", []int64{3}},
		{"?estadoAtencion=atendida", "admin", []int64{4}},
		{"?nivel=critico&estadoEnvio=pendiente&usuarioId=1", "admin", []int64{1}},
		{"?limit=2", "admin", []int64{5, 4}},
		{"?limit=2&cursor=4", "admin", []int64{3, 2}},
	} {
		if got := a.ids(tc.query, tc.token); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s %q: %v, se esperaba %v", tc.token, tc.query, got, tc.want)
		}
	}
	if data := a.want(200, "GET", "?limit=2", "admin", ""); !strings.Contains(data, `"nextCursor":4`) {
		t.Errorf("falta nextCursor: %s", data)
	}
	if data := a.want(200, "GET", "?limit=5", "admin", ""); !strings.Contains(data, `"nextCursor":null`) ||
		strings.Contains(data, "+527710000") || strings.Contains(data, `"mensaje"`) {
		t.Errorf("la lista termina en null, sin teléfonos completos ni mensajes: %s", data)
	}
	for _, query := range []string{"nivel=critica", "estadoEnvio=x", "estadoAtencion=x", "desde=ayer", "hasta=2026-12-01",
		"desde=" + to + "&hasta=" + from, "deviceId=0", "usuarioId=x", "cursor=-1", "limit=0", "limit=101"} {
		a.want(400, "GET", "?"+query, "admin", "")
	}
	a.want(401, "GET", "", "", "")
}

func TestWhatsAppHistoryDetail(t *testing.T) {
	a := newWhatsAppAPI(t)
	a.seedHistory()
	var d whatsapp.Detalle
	if err := json.Unmarshal([]byte(a.want(200, "GET", "/2", "lector", "")), &d); err != nil {
		t.Fatal(err)
	}
	var sent string
	if err := a.pool.QueryRow(t.Context(), `SELECT mensaje FROM notificaciones_whatsapp WHERE id=2`).Scan(&sent); err != nil {
		t.Fatal(err)
	}
	if d.Mensaje != sent || sent == "" || d.Recomendacion == "" || *d.Dispositivo != "R1" || *d.UsuarioNombre != "Lector de prueba" ||
		d.Telefono != "+52771****002" || *d.IDExterno != "wamid.1" || d.EnviadoEn == nil {
		t.Fatalf("detalle: %+v", d)
	}
	a.want(404, "GET", "/1", "lector", "") // es del admin
	a.want(404, "GET", "/5", "lector", "") // de un usuario eliminado
	a.want(200, "GET", "/1", "admin", "")
	a.want(200, "GET", "/5", "admin", "")
	a.want(404, "GET", "/99", "admin", "")
	a.want(400, "GET", "/abc", "admin", "")

	// Sin la alerta, el dispositivo sale de lo que decía el mensaje.
	if _, err := a.pool.Exec(t.Context(), `UPDATE notificaciones_whatsapp SET alerta_id=NULL WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	if data := a.want(200, "GET", "/2", "lector", ""); !strings.Contains(data, `"dispositivo":"R1 (192.0.2.10)"`) {
		t.Fatalf("dispositivo sin alerta: %s", data)
	}
}

func TestWhatsAppHistoryEdit(t *testing.T) {
	a := newWhatsAppAPI(t)
	a.seedHistory()
	data := a.want(200, "PATCH", "/2", "lector", `{"estadoAtencion":"en_revision","nota":"  Voy al sitio "}`)
	if !strings.Contains(data, `"estadoAtencion":"en_revision"`) || !strings.Contains(data, `"nota":"Voy al sitio"`) ||
		a.want(200, "GET", "/2", "lector", "") != data {
		t.Fatalf("edición del lector: %s", data)
	}
	entries := a.audit()
	if len(entries) != 1 || entries[0].UserID != 2 || entries[0].UserName != "Lector de prueba" ||
		entries[0].Action != "notificacion_whatsapp.editar" || entries[0].ResourceID != 2 {
		t.Fatalf("bitácora: %+v", entries)
	}
	assertAuditJSON(t, entries[0].Detail, `{"dispositivo":"R1","cambios":{
"estadoAtencion":{"antes":"sin_revisar","despues":"en_revision"},"nota":{"antes":"","despues":"Voy al sitio"}}}`)

	// Repetir lo mismo no escribe; omitir un campo lo conserva.
	if again := a.want(200, "PATCH", "/2", "lector", `{"nota":"Voy al sitio"}`); again != data || len(a.audit()) != 1 {
		t.Fatalf("edición sin cambios: %s", again)
	}
	if data := a.want(200, "PATCH", "/2", "admin", `{"nota":""}`); !strings.Contains(data, `"estadoAtencion":"en_revision"`) || len(a.audit()) != 2 {
		t.Fatalf("edición del admin: %s", data)
	}

	for _, body := range []string{`{}`, `null`, `[]`, `{"nota":null}`, `{"nota":5}`, `{"estadoAtencion":"cerrada"}`,
		`{"mensaje":"otro"}`, `{"nota":"x","estadoEnvio":"enviado"}`, `{"nota":"` + strings.Repeat("x", 2001) + `"}`} {
		a.want(400, "PATCH", "/2", "admin", body)
	}
	a.want(404, "PATCH", "/1", "lector", `{"nota":"ajena"}`)
	a.want(404, "PATCH", "/99", "admin", `{"nota":"x"}`)
	a.want(401, "PATCH", "/2", "", `{"nota":"x"}`)
	if status, _ := a.send("PATCH", "/2", "lector", `{"nota":"x"}`, false); status != 403 {
		t.Fatalf("sin CSRF: %d", status)
	}
	var note string
	if err := a.pool.QueryRow(t.Context(), `SELECT string_agg(nota,'') FROM notificaciones_whatsapp`).Scan(&note); err != nil || note != "" || len(a.audit()) != 2 {
		t.Fatalf("una petición rechazada cambió algo: %q, %v", note, err)
	}
}

func TestWhatsAppHistoryDelete(t *testing.T) {
	a := newWhatsAppAPI(t)
	a.seedHistory()
	a.want(403, "DELETE", "/2", "lector", "") // ni las suyas
	a.want(401, "DELETE", "/2", "", "")
	if status, _ := a.send("DELETE", "/2", "admin", "", false); status != 403 {
		t.Fatalf("sin CSRF: %d", status)
	}
	if got := a.ids("", "admin"); len(got) != 5 || len(a.audit()) != 0 {
		t.Fatalf("una petición rechazada borró algo: %v", got)
	}
	a.want(204, "DELETE", "/2", "admin", "")
	a.want(404, "DELETE", "/2", "admin", "")
	if got := a.ids("", "admin"); !reflect.DeepEqual(got, []int64{5, 4, 3, 1}) {
		t.Fatalf("quedan %v", got)
	}
	entries := a.audit()
	if len(entries) != 1 || entries[0].UserID != 1 || entries[0].Action != "notificacion_whatsapp.eliminar" || entries[0].ResourceID != 2 {
		t.Fatalf("bitácora: %+v", entries)
	}
	assertAuditJSON(t, entries[0].Detail, `{"dispositivo":"R1","nivel":"critico","descripcion":"El dispositivo no responde.",
"destinatario":"Lector de prueba","telefono":"+52771****002","estadoEnvio":"enviado","creadoEn":"2026-12-02T10:00:00Z"}`)
}

func TestWhatsAppTestMessage(t *testing.T) {
	a := newWhatsAppAPI(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := a.pool.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
	a.want(401, "POST", "/prueba", "", "")
	if status, _ := a.send("POST", "/prueba", "lector", "", false); status != 403 {
		t.Fatalf("sin CSRF: %d", status)
	}
	exec(`UPDATE whatsapp_ajustes SET activo=FALSE`)
	a.want(409, "POST", "/prueba", "lector", "")
	exec(`UPDATE whatsapp_ajustes SET activo=TRUE`)

	// Varias peticiones a la vez: solo una pasa.
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for range 5 {
		wg.Go(func() {
			status, _ := a.send("POST", "/prueba", "lector", "", true)
			mu.Lock()
			defer mu.Unlock()
			codes[status]++
		})
	}
	wg.Wait()
	if codes[202] != 1 || codes[429] != 4 {
		t.Fatalf("respuestas: %v", codes)
	}
	a.want(202, "POST", "/prueba", "admin", "") // la espera es por persona

	worker := whatsapp.Worker{Cola: NewWhatsAppQueue(a.pool), Enviador: whatsapp.EnviadorLog{Logf: t.Logf}, Logf: t.Logf}
	if n, err := worker.Ciclo(t.Context()); err != nil || n != 2 {
		t.Fatalf("envío de las pruebas: %d, %v", n, err)
	}
	rows := waRows(t, a.pool)
	if len(rows) != 2 || rows[0].userID != 2 || rows[0].phone != "+527710000002" || rows[0].alertID != nil ||
		rows[0].state != "enviado" || len(rows[0].params) != 5 {
		t.Fatalf("filas de prueba: %+v", rows)
	}
	if got := a.ids("?estadoEnvio=enviado", "lector"); len(got) != 1 {
		t.Fatalf("la prueba aparece en el historial propio: %v", got)
	}

	exec(`UPDATE notificaciones_whatsapp SET creado_en=now()-interval '61 seconds'`)
	a.want(202, "POST", "/prueba", "lector", "")
	exec(`UPDATE users SET whatsapp_activo=FALSE,telefono_whatsapp=NULL WHERE id=1`)
	exec(`UPDATE notificaciones_whatsapp SET creado_en=now()-interval '61 seconds'`)
	a.want(400, "POST", "/prueba", "admin", "")
}
