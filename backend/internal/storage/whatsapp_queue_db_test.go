package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/whatsapp"

	"github.com/jackc/pgx/v5/pgxpool"
)

type waRow struct {
	alertID  *int64
	userID   int64
	phone    string
	level    string
	state    string
	attempts int
	message  string
	desc     string
	rec      string
	params   []string
	lastErr  *string
	external *string
}

func waRows(t *testing.T, pool *pgxpool.Pool) []waRow {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT alerta_id,usuario_id,telefono,nivel,estado_envio,intentos,mensaje,
  descripcion,recomendacion,parametros,ultimo_error,id_externo FROM notificaciones_whatsapp ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var list []waRow
	for rows.Next() {
		var r waRow
		if err := rows.Scan(&r.alertID, &r.userID, &r.phone, &r.level, &r.state, &r.attempts, &r.message,
			&r.desc, &r.rec, &r.params, &r.lastErr, &r.external); err != nil {
			t.Fatal(err)
		}
		list = append(list, r)
	}
	return list
}

// Usuarios 1 y 2 activos con WhatsApp; 3 inactivo con WhatsApp; 4 activo sin activarlo.
func seedWhatsAppUsers(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	seedUsers(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE users SET telefono_whatsapp='+52771000000'||id, whatsapp_activo=TRUE WHERE id IN (1,2,3)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,nombre,password_hash,active,telefono_whatsapp)
VALUES (4,'sinwa@example.test','Sin WhatsApp','x',TRUE,'+527710000004'); INSERT INTO user_roles(user_id,rol) VALUES (4,'lector')`); err != nil {
		t.Fatal(err)
	}
}

type deviceRecorder struct {
	t      *testing.T
	store  *DeviceStore
	target devices.ProbeTarget
	at     time.Time
}

func newDeviceRecorder(t *testing.T, pool *pgxpool.Pool, name string) *deviceRecorder {
	t.Helper()
	r := &deviceRecorder{t: t, store: NewDeviceStore(pool, nil)}
	if err := pool.QueryRow(context.Background(), `INSERT INTO devices(nombre,ip,tipo,metodo)
VALUES($1,'192.0.2.' || (10 + (SELECT count(*) FROM devices)),'router','ping')
RETURNING id,updated_at`, name).Scan(&r.target.DeviceID, &r.target.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	r.at = r.target.UpdatedAt
	return r
}

func (r *deviceRecorder) record(ok bool, cpu *int) {
	r.t.Helper()
	r.at = r.at.Add(15 * time.Second)
	code, state := "ok", "online"
	if !ok {
		code, state = "timeout", "offline"
	}
	sample := monitoring.AvailabilitySample{DeviceID: r.target.DeviceID, SampledAt: r.at, Available: &ok, DiagnosticCode: &code, CPU: cpu}
	if err := r.store.RecordAvailability(context.Background(), r.target, sample, state, 3); err != nil {
		r.t.Fatal(err)
	}
}

func (r *deviceRecorder) outage() {
	r.t.Helper()
	r.record(true, nil)
	for range 3 {
		r.record(false, nil)
	}
}

// Al abrir y al resolver sola una alerta se encola un mensaje por cada
// destinatario, con el texto, la descripción, la recomendación y los
// parámetros de la plantilla.
func TestWhatsAppEnqueueOnOpenAndResolve(t *testing.T) {
	pool := testDatabase(t)
	seedWhatsAppUsers(t, pool)
	device := newDeviceRecorder(t, pool, "Router-Core")

	device.outage()
	rows := waRows(t, pool)
	if len(rows) != 2 || rows[0].userID != 1 || rows[1].userID != 2 {
		t.Fatalf("solo usuarios activos con WhatsApp y teléfono: %+v", rows)
	}
	r := rows[0]
	if r.level != alerts.LevelCritical || r.state != "pendiente" || r.attempts != 0 || r.phone != "+527710000001" ||
		!strings.HasPrefix(r.message, "🔴 Alerta CRÍTICA — monitor-red\nDispositivo: Router-Core (192.0.2.10)\nDescripción: El dispositivo no responde.\nHora: ") ||
		r.desc != "El dispositivo no responde." || r.rec != alerts.Recommendation(alerts.AvailabilityOutage, alerts.LevelCritical) ||
		len(r.params) != 5 || r.params[0] != "🔴 Crítico" || r.params[1] != "Router-Core (192.0.2.10)" {
		t.Fatalf("fila de apertura: %+v", r)
	}
	device.record(false, nil) // otro fallo no vuelve a encolar
	if n := len(waRows(t, pool)); n != 2 {
		t.Fatalf("la misma alerta no se encola dos veces: %d", n)
	}

	// El usuario 4 activa WhatsApp después de la apertura: no recibe el estable.
	if _, err := pool.Exec(context.Background(), `UPDATE users SET whatsapp_activo=TRUE WHERE id=4`); err != nil {
		t.Fatal(err)
	}
	device.record(true, nil)
	rows = waRows(t, pool)
	if len(rows) != 4 || rows[2].userID != 1 || rows[3].userID != 2 || rows[2].level != alerts.LevelStable || rows[3].level != alerts.LevelStable ||
		!strings.HasPrefix(rows[2].message, "🟢 ESTABLE: alerta resuelta — monitor-red") ||
		rows[2].desc != "El dispositivo volvió a responder." || *rows[2].alertID != *rows[0].alertID {
		t.Fatalf("aviso estable: %+v", rows[2:])
	}

	// Resolverla a mano no manda el aviso estable: no significa que el equipo volvió.
	device.outage()
	var alertID int64
	if err := pool.QueryRow(context.Background(), `SELECT max(id) FROM alerts`).Scan(&alertID); err != nil {
		t.Fatal(err)
	}
	before := len(waRows(t, pool))
	if _, err := NewAlertStore(pool).Resolve(context.Background(), alertID, 1); err != nil {
		t.Fatal(err)
	}
	if n := len(waRows(t, pool)); n != before {
		t.Fatalf("la resolución manual no encola WhatsApp: %d → %d", before, n)
	}

	// Las alertas de uso llevan la descripción con el valor medido.
	if _, err := pool.Exec(context.Background(), `UPDATE monitor_settings SET muestras_umbral=1 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `UPDATE whatsapp_ajustes SET niveles='{bajo,medio,critico,estable}' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	cpu := 87
	device.record(true, &cpu)
	rows = waRows(t, pool)
	last := rows[len(rows)-1]
	if last.level != alerts.LevelLow || last.desc != "La CPU está al 87 % (umbral 80 %, 1 muestra)." ||
		!strings.HasPrefix(last.message, "🟡 Alerta de nivel BAJO") {
		t.Fatalf("aviso de CPU: %+v", last)
	}
}

// Anti-spam: la misma alerta del mismo equipo no se repite dentro de la
// ventana, y si la apertura se saltó tampoco se manda su aviso estable. Con el
// switch apagado no se encola nada. Ambos ajustes se leen de la base.
func TestWhatsAppAntiSpamAndSwitch(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	seedWhatsAppUsers(t, pool)
	device := newDeviceRecorder(t, pool, "R1")
	other := newDeviceRecorder(t, pool, "R2")
	count := func(level string) (n int) {
		for _, r := range waRows(t, pool) {
			if r.level == level {
				n++
			}
		}
		return n
	}

	device.outage()
	device.record(true, nil)
	device.outage() // segunda caída dentro de los 15 minutos
	if n := count(alerts.LevelCritical); n != 2 {
		t.Fatalf("la caída repetida no debe volver a avisar: %d", n)
	}
	other.outage() // otro equipo sí avisa
	if n := count(alerts.LevelCritical); n != 4 {
		t.Fatalf("el anti-spam es por equipo: %d", n)
	}
	device.record(true, nil)
	if n := count(alerts.LevelStable); n != 2 {
		t.Fatalf("sin aviso de apertura (anti-spam) no hay aviso estable: %d", n)
	}
	other.record(true, nil)
	if n := count(alerts.LevelStable); n != 4 {
		t.Fatalf("la recuperación de una alerta avisada sí se envía: %d", n)
	}

	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET antispam_minutos=0 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	device.outage()
	if n := count(alerts.LevelCritical); n != 6 {
		t.Fatalf("con anti-spam 0 se avisa cada caída: %d", n)
	}

	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET activo=FALSE WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	before := len(waRows(t, pool))
	device.record(true, nil) // su apertura se avisó, pero con el switch apagado no se encola
	other.outage()
	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET activo=TRUE WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	other.record(true, nil) // abrió con el switch apagado: tampoco hay aviso estable
	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET activo=FALSE WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	device.outage()
	if n := len(waRows(t, pool)); n != before {
		t.Fatalf("con el switch apagado no se encola: %d → %d", before, n)
	}
}

func insertPending(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	for i := range n {
		if _, err := pool.Exec(context.Background(), `INSERT INTO notificaciones_whatsapp(usuario_id,telefono,nivel,descripcion,recomendacion,mensaje,parametros)
VALUES (1,'+527710000001','estable','d','r',$1,'["a","b","c","d","e"]')`, fmt.Sprintf("mensaje %d", i+1)); err != nil {
			t.Fatal(err)
		}
	}
}

type countingSender struct {
	mu    sync.Mutex
	sends map[string]int
}

func (s *countingSender) Enviar(ctx context.Context, telefono string, msg whatsapp.Mensaje) (string, error) {
	time.Sleep(2 * time.Millisecond) // simula la latencia del proveedor
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sends[msg.Texto]++
	return "", nil
}

// Dos réplicas con su propio worker contra la misma base: cada mensaje sale
// una sola vez.
func TestWhatsAppTwoWorkersSendEachMessageOnce(t *testing.T) {
	pool := testDatabase(t)
	seedUsers(t, pool)
	insertPending(t, pool, 40)
	sender := &countingSender{sends: make(map[string]int)}
	var replicas sync.WaitGroup
	var perReplica [2]int
	for i := range 2 {
		// Cada réplica tiene su propio pool, como app1 y app2.
		replica, err := pgxpool.New(context.Background(), pool.Config().ConnString())
		if err != nil {
			t.Fatal(err)
		}
		defer replica.Close()
		worker := whatsapp.Worker{Cola: NewWhatsAppQueue(replica), Enviador: sender, Lote: 7, Logf: t.Logf}
		replicas.Go(func() {
			for {
				n, err := worker.Ciclo(context.Background())
				if err != nil {
					t.Error(err)
					return
				}
				if n == 0 {
					return
				}
				perReplica[i] += n
			}
		})
	}
	replicas.Wait()
	if perReplica[0] == 0 || perReplica[1] == 0 || perReplica[0]+perReplica[1] != 40 {
		t.Fatalf("las dos réplicas deben repartirse los 40 mensajes: %v", perReplica)
	}
	if len(sender.sends) != 40 {
		t.Fatalf("se esperaban 40 mensajes distintos, salieron %d", len(sender.sends))
	}
	for text, n := range sender.sends {
		if n != 1 {
			t.Fatalf("%q salió %d veces", text, n)
		}
	}
	for _, r := range waRows(t, pool) {
		if r.state != "enviado" || r.attempts != 1 {
			t.Fatalf("fila sin enviar: %+v", r)
		}
	}
}

type flakySender struct{ failures int }

func (s *flakySender) Enviar(context.Context, string, whatsapp.Mensaje) (string, error) {
	if s.failures > 0 {
		s.failures--
		return "", errors.New("número no autorizado en el modo de prueba")
	}
	return "wamid.ok", nil
}

// Reintentos con espera creciente: tras 3 fallos la fila queda fallida con el
// error; si un reintento sale bien, queda enviada.
func TestWhatsAppRetries(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	seedUsers(t, pool)
	insertPending(t, pool, 1)
	sender := &flakySender{failures: 99}
	worker := whatsapp.Worker{Cola: NewWhatsAppQueue(pool), Enviador: sender, Logf: t.Logf}
	retryNow := func() {
		if _, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET siguiente_intento=now()`); err != nil {
			t.Fatal(err)
		}
	}
	waitOf := func() time.Duration {
		var seconds float64
		if err := pool.QueryRow(ctx, `SELECT EXTRACT(EPOCH FROM siguiente_intento - actualizado_en) FROM notificaciones_whatsapp`).Scan(&seconds); err != nil {
			t.Fatal(err)
		}
		return time.Duration(seconds * float64(time.Second)).Round(time.Second)
	}

	for attempt, wait := range []time.Duration{30 * time.Second, 60 * time.Second} {
		if n, err := worker.Ciclo(ctx); n != 1 || err != nil {
			t.Fatalf("intento %d: %d %v", attempt+1, n, err)
		}
		r := waRows(t, pool)[0]
		if r.state != "pendiente" || r.attempts != attempt+1 || r.lastErr == nil || *r.lastErr != "número no autorizado en el modo de prueba" || waitOf() != wait {
			t.Fatalf("intento %d: %+v, espera %s", attempt+1, r, waitOf())
		}
		if n, _ := worker.Ciclo(ctx); n != 0 {
			t.Fatalf("antes de la espera no se reintenta")
		}
		retryNow()
	}
	if n, _ := worker.Ciclo(ctx); n != 1 {
		t.Fatal("tercer intento")
	}
	if r := waRows(t, pool)[0]; r.state != "fallido" || r.attempts != 3 || r.lastErr == nil {
		t.Fatalf("tras 3 fallos queda fallida: %+v", r)
	}
	retryNow()
	if n, _ := worker.Ciclo(ctx); n != 0 {
		t.Fatal("una fila fallida no se vuelve a enviar")
	}

	// Falla una vez y el reintento sale bien.
	if _, err := pool.Exec(ctx, `DELETE FROM notificaciones_whatsapp`); err != nil {
		t.Fatal(err)
	}
	insertPending(t, pool, 1)
	sender.failures = 1
	worker.Ciclo(ctx)
	retryNow()
	worker.Ciclo(ctx)
	if r := waRows(t, pool)[0]; r.state != "enviado" || r.attempts != 2 || r.lastErr != nil || r.external == nil || *r.external != "wamid.ok" {
		t.Fatalf("reintento exitoso: %+v", r)
	}

	// Switch apagado: los pendientes quedan fallidos con el motivo y no salen.
	insertPending(t, pool, 2)
	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET activo=FALSE WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	sender.failures = 99
	if n, err := worker.Ciclo(ctx); n != 0 || err != nil {
		t.Fatalf("con el switch apagado: %d %v", n, err)
	}
	for _, r := range waRows(t, pool)[1:] {
		if r.state != "fallido" || r.attempts != 0 || r.lastErr == nil || *r.lastErr != whatsapp.MotivoDesactivado {
			t.Fatalf("pendiente con el switch apagado: %+v", r)
		}
	}
}
