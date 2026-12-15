package storage

import (
	"context"
	"io/fs"
	"reflect"
	"strings"
	"sync"
	"testing"

	"monitor-red/backend/internal/audit"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// insertAged agrega un registro con la antigüedad indicada (intervalo de PostgreSQL).
func insertAged(t *testing.T, pool *pgxpool.Pool, age string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `INSERT INTO notificaciones_whatsapp
(usuario_id,telefono,nivel,descripcion,recomendacion,mensaje,creado_en,estado_envio,enviado_en)
VALUES (1,'+527710000001','critico','d','r',$1,now()-$1::text::interval,'enviado',now())`, age); err != nil {
		t.Fatal(err)
	}
}

func remaining(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT mensaje FROM notificaciones_whatsapp ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func cleanupEntries(t *testing.T, pool *pgxpool.Pool) []audit.Entry {
	t.Helper()
	entries, err := NewAuditStore(pool).List(context.Background(), audit.Query{Resource: "notificacion_whatsapp", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// Solo se borran los registros viejos, una vez al día, y la bitácora lo
// registra a nombre de Sistema.
func TestWhatsAppRetention(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	seedUsers(t, pool)
	queue := NewWhatsAppQueue(pool)
	for _, age := range []string{"200 days", "90 days 1 minute", "89 days 23 hours", "1 day", "0"} {
		insertAged(t, pool, age)
	}

	for _, days := range []int{-1, 0, 366} {
		if _, err := queue.Limpiar(ctx, days); err == nil {
			t.Fatalf("%d días debía rechazarse", days)
		}
	}
	r, err := queue.Limpiar(ctx, 90)
	if err != nil || !r.Ejecutada || r.Eliminados != 2 {
		t.Fatalf("limpieza: %+v, %v", r, err)
	}
	if got := remaining(t, pool); !reflect.DeepEqual(got, []string{"89 days 23 hours", "1 day", "0"}) {
		t.Fatalf("registros conservados: %v", got)
	}
	entries := cleanupEntries(t, pool)
	if len(entries) != 1 || entries[0].UserID != 0 || entries[0].UserName != "Sistema" ||
		entries[0].Action != "notificacion_whatsapp.limpiar" || entries[0].ResourceID != 0 {
		t.Fatalf("bitácora: %+v", entries)
	}
	assertAuditJSON(t, entries[0].Detail, `{"eliminados":2,"retencionDias":90}`)

	// El mismo día no se repite (por ejemplo, tras un reinicio); al siguiente sí.
	insertAged(t, pool, "100 days")
	if r, err := queue.Limpiar(ctx, 90); err != nil || r.Ejecutada || len(remaining(t, pool)) != 4 {
		t.Fatalf("segunda limpieza del día: %+v, %v", r, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET ultima_limpieza=now()-interval '1 day'`); err != nil {
		t.Fatal(err)
	}
	if r, err := queue.Limpiar(ctx, 90); err != nil || !r.Ejecutada || r.Eliminados != 1 {
		t.Fatalf("limpieza del día siguiente: %+v, %v", r, err)
	}
}

// Si la bitácora falla no se borra nada y la limpieza del día sigue pendiente.
func TestWhatsAppRetentionIsAtomic(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	seedUsers(t, pool)
	queue := NewWhatsAppQueue(pool)
	insertAged(t, pool, "100 days")
	if _, err := pool.Exec(ctx, `ALTER TABLE audit_log ADD CONSTRAINT audit_test_failure CHECK (false) NOT VALID`); err != nil {
		t.Fatal(err)
	}
	if r, err := queue.Limpiar(ctx, 90); err == nil || r.Ejecutada || len(remaining(t, pool)) != 1 {
		t.Fatalf("debía fallar sin borrar: %+v, %v", r, err)
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE audit_log DROP CONSTRAINT audit_test_failure`); err != nil {
		t.Fatal(err)
	}
	if r, err := queue.Limpiar(ctx, 90); err != nil || r.Eliminados != 1 {
		t.Fatalf("reintento: %+v, %v", r, err)
	}
}

// Dos réplicas a la vez: limpia una sola y hay una sola entrada en la bitácora.
func TestWhatsAppRetentionRunsOnceAcrossReplicas(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	seedUsers(t, pool)
	for range 20 {
		insertAged(t, pool, "100 days")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	runs, deleted := 0, int64(0)
	start := make(chan struct{})
	for range 2 {
		replica, err := pgxpool.New(ctx, pool.Config().ConnString())
		if err != nil {
			t.Fatal(err)
		}
		defer replica.Close()
		for range 5 {
			wg.Go(func() {
				<-start
				r, err := NewWhatsAppQueue(replica).Limpiar(ctx, 90)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					t.Error(err)
				}
				if r.Ejecutada {
					runs++
				}
				deleted += r.Eliminados
			})
		}
	}
	close(start)
	wg.Wait()
	if runs != 1 || deleted != 20 || len(cleanupEntries(t, pool)) != 1 {
		t.Fatalf("ejecuciones %d, eliminados %d, bitácora %d", runs, deleted, len(cleanupEntries(t, pool)))
	}

	// Con el candado en la otra réplica no espera ni limpia.
	if _, err := pool.Exec(ctx, `UPDATE whatsapp_ajustes SET ultima_limpieza=NULL`); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, whatsAppCleanupLock); err != nil {
		t.Fatal(err)
	}
	if r, err := NewWhatsAppQueue(pool).Limpiar(ctx, 90); err != nil || r.Ejecutada {
		t.Fatalf("con el candado ocupado: %+v, %v", r, err)
	}
}

func TestWhatsAppRetentionMigrationUpDownUp(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	db := stdlib.OpenDB(*pool.Config().ConnConfig)
	defer db.Close()
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 21); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 22); err != nil {
		t.Fatal(err)
	}
	if r, err := NewWhatsAppQueue(pool).Limpiar(ctx, 90); err != nil || !r.Ejecutada {
		t.Fatalf("limpieza tras volver a subir: %+v, %v", r, err)
	}
	// Con entradas de la limpieza en la bitácora el Down se rechaza.
	if _, err := provider.DownTo(ctx, 21); err == nil || !strings.Contains(err.Error(), "existe auditoría de notificaciones de WhatsApp") {
		t.Fatalf("Down debía rechazarse: %v", err)
	}
	if n := len(cleanupEntries(t, pool)); n != 1 {
		t.Fatalf("Down fallido alteró la bitácora: %d", n)
	}
}
