package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/notifications"
	"monitor-red/backend/internal/tickets"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testDatabase crea una base temporal con las migraciones aplicadas y la
// borra al terminar. Solo corre con TEST_DATABASE_URL, por ejemplo
// postgres://usuario:clave@127.0.0.1:55432/postgres?sslmode=disable; el
// usuario necesita permiso CREATEDB. Nunca toca la base de esa URL.
func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("define TEST_DATABASE_URL para las pruebas con PostgreSQL")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	suffix := make([]byte, 6)
	_, _ = rand.Read(suffix)
	name := "monitor_red_test_" + hex.EncodeToString(suffix)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		admin.Close(ctx)
		t.Fatal(err)
	}
	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	target.Path = "/" + name
	if err := Migrate(ctx, target.String()); err != nil {
		t.Fatal(err)
	}
	pool, err := Connect(ctx, target.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("no se pudo borrar %s: %v", name, err)
		}
		admin.Close(ctx)
	})
	return pool
}

type inboxEntry struct {
	userID           int64
	kind, title, msg string
	alertID          *int64
	ticketID         *int64
}

func inboxOf(t *testing.T, pool *pgxpool.Pool) []inboxEntry {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT user_id,tipo,titulo,mensaje,alert_id,ticket_id FROM notifications ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (inboxEntry, error) {
		var e inboxEntry
		return e, row.Scan(&e.userID, &e.kind, &e.title, &e.msg, &e.alertID, &e.ticketID)
	})
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// Usuarios: 1 admin activo, 2 lector activo, 3 lector inactivo.
func seedUsers(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO users(id,email,nombre,password_hash,active) VALUES
 (1,'admin@example.test','Admin de prueba','x',TRUE),
 (2,'lector@example.test','Lector de prueba','x',TRUE),
 (3,'inactivo@example.test','Inactivo','x',FALSE);
 INSERT INTO user_roles(user_id,rol) VALUES (1,'admin'),(2,'lector'),(3,'lector')`)
	if err != nil {
		t.Fatal(err)
	}
}

func seedLegacyUsers(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `INSERT INTO users(id,email,nombre,password_hash,rol,active) VALUES
 (1,'admin@example.test','Admin de prueba','x','admin',TRUE),
 (2,'lector@example.test','Lector de prueba','x','lector',TRUE),
 (3,'inactivo@example.test','Inactivo','x','lector',FALSE)`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTicketAssignmentNotifiesOnlyTheNewAssignee(t *testing.T) {
	pool := testDatabase(t)
	seedUsers(t, pool)
	ctx := context.Background()
	store := NewTicketStore(pool)
	id := func(v int64) *int64 { return &v }

	first, err := store.Create(ctx, tickets.Create{Title: "Revisar enlace", AssigneeID: id(2)}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, tickets.Create{Title: "Mío", AssigneeID: id(1)}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, tickets.Create{Title: "Inactivo", AssigneeID: id(3)}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, tickets.Create{Title: "Nadie", AssigneeID: id(99)}, 1); err != tickets.ErrAssigneeNotFound {
		t.Fatalf("responsable inexistente: %v", err)
	}
	if got := inboxOf(t, pool); len(got) != 1 || got[0].userID != 2 || got[0].kind != notifications.TicketAssigned ||
		got[0].title != "Ticket #1 asignado" || got[0].msg != `Se te asignó el ticket "Revisar enlace".` ||
		got[0].ticketID == nil || *got[0].ticketID != first.ID || got[0].alertID != nil {
		t.Fatalf("al crear solo se avisa al responsable activo que no es el creador: %+v", got)
	}

	title := "Revisar enlace Gi1"
	for _, changes := range []tickets.Changes{
		{Assignment: tickets.Assignment{Present: true, ID: id(2)}}, // mismo responsable
		{Title: &title}, // sin tocar la asignación
		{Assignment: tickets.Assignment{Present: true}}, // quitarla
	} {
		if _, err := store.Update(ctx, first.ID, changes, 1); err != nil {
			t.Fatal(err)
		}
	}
	if got := inboxOf(t, pool); len(got) != 1 {
		t.Fatalf("sin cambio de responsable no se avisa: %+v", got)
	}
	if _, err := store.Update(ctx, first.ID, tickets.Changes{Assignment: tickets.Assignment{Present: true, ID: id(2)}}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Update(ctx, 2, tickets.Changes{Assignment: tickets.Assignment{Present: true, ID: id(2)}}, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Update(ctx, 99, tickets.Changes{Title: &title}, 1); err != tickets.ErrNotFound {
		t.Fatalf("ticket inexistente: %v", err)
	}
	got := inboxOf(t, pool)
	if len(got) != 2 || got[1].userID != 2 || got[1].msg != `Se te asignó el ticket "Revisar enlace Gi1".` {
		t.Fatalf("reasignar avisa; asignarse a sí mismo no: %+v", got)
	}
}

func TestAlertsNotifyActiveUsers(t *testing.T) {
	t.Setenv("MONITOR_INTERVAL", "")
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "3")
	pool := testDatabase(t)
	seedUsers(t, pool)
	ctx := context.Background()
	var target devices.ProbeTarget
	err := pool.QueryRow(ctx, `INSERT INTO devices(nombre,ip,tipo,metodo) VALUES('R1','192.0.2.1','router','ping')
RETURNING id,updated_at`).Scan(&target.DeviceID, &target.UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	deviceStore := NewDeviceStore(pool, nil)
	settings, err := NewMonitorSettingsStore(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	at := target.UpdatedAt
	record := func(ok bool) {
		t.Helper()
		at = at.Add(15 * time.Second)
		code, state := "ok", "online"
		if !ok {
			code, state = "timeout", "offline"
		}
		sample := monitoring.AvailabilitySample{DeviceID: target.DeviceID, SampledAt: at, Available: &ok, DiagnosticCode: &code}
		current, _ := settings.Snapshot()
		if err := deviceStore.RecordAvailability(ctx, target, sample, state, current.FailureThreshold); err != nil {
			t.Fatal(err)
		}
	}
	countOf := func(kind string) (n int) {
		for _, e := range inboxOf(t, pool) {
			if e.kind == kind {
				n++
			}
		}
		return n
	}

	// Primera caída: se confirma al tercer fallo y se resuelve sola.
	record(true)
	record(false)
	record(false)
	if n := countOf(notifications.AlertOpened); n != 0 {
		t.Fatalf("antes del umbral no hay aviso: %d", n)
	}
	record(false)
	record(false) // un cuarto fallo no abre otra alerta
	opened := inboxOf(t, pool)
	if len(opened) != 2 || opened[0].userID != 1 || opened[1].userID != 2 {
		t.Fatalf("solo los usuarios activos reciben el aviso: %+v", opened)
	}
	for _, e := range opened {
		if e.kind != notifications.AlertOpened || e.title != "Alerta crítica: R1" ||
			e.msg != "El equipo dejó de responder. Se abrió el ticket #1." ||
			e.alertID == nil || *e.alertID != 1 || e.ticketID == nil || *e.ticketID != 1 {
			t.Fatalf("aviso de apertura: %+v", e)
		}
	}
	record(true)
	record(true)
	resolved := inboxOf(t, pool)[2:]
	if len(resolved) != 2 || resolved[0].userID != 1 || resolved[1].userID != 2 {
		t.Fatalf("la resolución automática avisa una vez a cada activo: %+v", resolved)
	}
	for _, e := range resolved {
		if e.kind != notifications.AlertResolved || e.title != "Alerta resuelta: R1" ||
			e.msg != "El monitoreo volvió a ver el equipo disponible." || *e.alertID != 1 || *e.ticketID != 1 {
			t.Fatalf("aviso de resolución automática: %+v", e)
		}
	}

	// Segunda caída, resuelta a mano dos veces: solo la primera avisa.
	record(false)
	record(false)
	actor := audit.WithActor(ctx, audit.Actor{ID: 1, Name: "Admin de prueba"})
	if _, err := settings.Patch(actor, monitoring.SettingsPatch{FailureThreshold: new(2)}); err != nil {
		t.Fatal(err)
	}
	if n := countOf(notifications.AlertOpened); n != 2 {
		t.Fatalf("editar el umbral no debe abrir alertas ni enviar avisos: %d", n)
	}
	record(false) // La siguiente observación puede contar la racha vigente.
	record(false)
	alertStore := NewAlertStore(pool)
	alert, err := alertStore.Resolve(ctx, 2, 1)
	if err != nil || alert.State != "resuelta" || alert.Severity != alerts.LevelCritical {
		t.Fatalf("resolver: %+v %v", alert, err)
	}
	if _, err := alertStore.Resolve(ctx, 2, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := alertStore.Resolve(ctx, 99, 1); err == nil {
		t.Fatal("una alerta inexistente debe dar error")
	}
	all := inboxOf(t, pool)
	if countOf(notifications.AlertOpened) != 4 || countOf(notifications.AlertResolved) != 4 {
		t.Fatalf("se esperaban 4 aperturas y 4 resoluciones: %+v", all)
	}
	last := all[len(all)-1]
	if last.msg != "La resolvió Admin de prueba." || *last.alertID != 2 || *last.ticketID != 2 {
		t.Fatalf("aviso de resolución manual: %+v", last)
	}

	// Al borrar el equipo y la alerta, las notificaciones se conservan sin enlace.
	if _, err := pool.Exec(ctx, `DELETE FROM alerts WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if first := inboxOf(t, pool)[0]; first.alertID != nil || first.ticketID == nil {
		t.Fatalf("borrar la alerta deja alertId en null: %+v", first)
	}
}

func TestNotificationStoreIsPerUser(t *testing.T) {
	pool := testDatabase(t)
	seedUsers(t, pool)
	ctx := context.Background()
	_, err := pool.Exec(ctx, `INSERT INTO notifications(user_id,tipo,titulo,mensaje,leida) VALUES
 (1,'ticket_asignado','a','',FALSE),(1,NULL,'fila vieja','',TRUE),(1,'alerta_abierta','c','',FALSE),(2,'alerta_abierta','d','',FALSE),(2,'alerta_abierta','e','',FALSE)`)
	if err != nil {
		t.Fatal(err)
	}
	store := NewNotificationStore(pool)
	unreadOnly := false
	page, unread, err := store.List(ctx, notifications.Query{UserID: 1, Read: &unreadOnly, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if unread != 2 || len(page) != 2 || page[0].ID != 3 || page[1].ID != 1 {
		t.Fatalf("página sin leer: %+v, noLeidas=%d", page, unread)
	}
	cursor := int64(3)
	page, _, err = store.List(ctx, notifications.Query{UserID: 1, Cursor: &cursor, Limit: 10})
	if err != nil || len(page) != 2 || page[0].ID != 2 || page[0].Type != nil {
		t.Fatalf("cursor y fila anterior a la migración: %+v %v", page, err)
	}
	if _, err := store.MarkRead(ctx, 1, 4); err != notifications.ErrNotFound {
		t.Fatalf("la notificación de otro usuario no existe para él: %v", err)
	}
	marked, err := store.MarkRead(ctx, 2, 4)
	if err != nil || !marked.Read {
		t.Fatalf("marcar propia: %+v %v", marked, err)
	}
	if err := store.MarkAllRead(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, unread, _ = store.List(ctx, notifications.Query{UserID: 1, Limit: 10}); unread != 0 {
		t.Fatalf("leer-todas deja la bandeja en 0: %d", unread)
	}
	var otherUnread int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id=2 AND NOT leida`).Scan(&otherUnread); err != nil || otherUnread != 1 {
		t.Fatalf("leer-todas no toca la bandeja de otro usuario: %d %v", otherUnread, err)
	}
}
