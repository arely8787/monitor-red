package storage

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Sube y baja la migración 00017 en una base con usuarios: los datos se
// conservan, los usuarios existentes quedan sin teléfono y con WhatsApp
// desactivado, y las restricciones rechazan valores inválidos.
func TestUserWhatsAppMigrationUpDownUp(t *testing.T) {
	pool := testDatabase(t) // base limpia migrada hasta la última versión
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

	hasColumns := func() bool {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
			WHERE table_name='users' AND column_name IN ('telefono_whatsapp','whatsapp_activo')`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 2
	}
	if !hasColumns() {
		t.Fatal("la base limpia no tiene las columnas de WhatsApp")
	}

	// Base con datos: bajar a 16, sembrar usuarios y volver a subir.
	if _, err := provider.DownTo(ctx, 16); err != nil {
		t.Fatalf("Down a 16: %v", err)
	}
	if hasColumns() {
		t.Fatal("Down no quitó las columnas")
	}
	seedLegacyUsers(t, pool)
	if _, err := provider.UpTo(ctx, 17); err != nil {
		t.Fatalf("Up a 17 con datos: %v", err)
	}
	var total, sinTelefono int
	if err := pool.QueryRow(ctx, `SELECT count(*),
		count(*) FILTER (WHERE telefono_whatsapp IS NULL AND NOT whatsapp_activo) FROM users`).Scan(&total, &sinTelefono); err != nil {
		t.Fatal(err)
	}
	if total != 3 || sinTelefono != 3 {
		t.Fatalf("usuarios existentes: total=%d sin teléfono=%d", total, sinTelefono)
	}

	// Valores válidos.
	if _, err := pool.Exec(ctx, `UPDATE users SET telefono_whatsapp='+527711234567', whatsapp_activo=true WHERE id=1`); err != nil {
		t.Fatalf("rechazó un teléfono válido: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET telefono_whatsapp='+14155550123' WHERE id=2`); err != nil {
		t.Fatalf("rechazó un teléfono de otro país: %v", err)
	}

	// Valores inválidos.
	for name, query := range map[string]string{
		"sin +":                  `UPDATE users SET telefono_whatsapp='527711234567' WHERE id=3`,
		"letras":                 `UPDATE users SET telefono_whatsapp='+52771abc4567' WHERE id=3`,
		"muy corto":              `UPDATE users SET telefono_whatsapp='+5277' WHERE id=3`,
		"activo sin teléfono":    `UPDATE users SET whatsapp_activo=true WHERE id=3`,
		"borrar teléfono activo": `UPDATE users SET telefono_whatsapp=NULL WHERE id=1`,
	} {
		_, err := pool.Exec(ctx, query)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
			t.Errorf("%s: se esperaba violación de CHECK, llegó %v", name, err)
		}
	}

	// Down con datos conserva los usuarios; Up de nuevo funciona.
	if _, err := provider.DownTo(ctx, 16); err != nil {
		t.Fatalf("Down a 16 con teléfonos: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&total); err != nil || total != 3 || hasColumns() {
		t.Fatalf("Down alteró los usuarios: total=%d, %v", total, err)
	}
	if _, err := provider.UpTo(ctx, 17); err != nil || !hasColumns() {
		t.Fatalf("Up de nuevo: %v", err)
	}
}
