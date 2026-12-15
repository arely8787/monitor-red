package storage

import (
	"io/fs"
	"slices"
	"testing"

	"monitor-red/backend/internal/auth"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestUserRolesMigrationUpDownUp(t *testing.T) {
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
	if _, err := provider.DownTo(ctx, 23); err != nil {
		t.Fatal(err)
	}
	seedLegacyUsers(t, pool)
	store := NewUserStore(pool)
	up := func() {
		t.Helper()
		if _, err := provider.UpTo(ctx, 24); err != nil {
			t.Fatal(err)
		}
		users, err := store.List(ctx, 0, 10)
		if err != nil || len(users) != 3 {
			t.Fatalf("usuarios: %d, %v", len(users), err)
		}
		for i, want := range []string{"admin", "lector", "lector"} {
			u := users[i]
			if u.ID != int64(i+1) || u.Active != (i < 2) || !slices.Equal(u.Roles, []string{want}) || u.Role != want {
				t.Fatalf("usuario tras migrar: %+v", u)
			}
		}
	}
	up()
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles VALUES (1,'lector'),(1,'operador'),(2,'operador'),(3,'operador');
 DELETE FROM user_roles WHERE user_id=3 AND rol='lector'`); err != nil {
		t.Fatal(err)
	}
	for email, want := range map[string][]string{
		"admin@example.test":    {"admin", "operador", "lector"},
		"lector@example.test":   {"operador", "lector"},
		"inactivo@example.test": {"operador"},
	} {
		u, _, err := store.FindLogin(ctx, email)
		if err != nil || !slices.Equal(u.Roles, want) || u.Role != want[0] {
			t.Fatalf("roles de %s: %v, principal %q, %v", email, u.Roles, u.Role, err)
		}
	}
	u, err := store.Update(ctx, 2, auth.Changes{Name: new("Otro nombre")}, nil)
	if err != nil || !slices.Equal(u.Roles, []string{"operador", "lector"}) || u.Version != 1 {
		t.Fatalf("edición sin cambio de roles: %+v, %v", u, err)
	}
	if _, err := provider.DownTo(ctx, 23); err != nil {
		t.Fatal(err)
	}
	var legacy []string
	if err := pool.QueryRow(ctx, "SELECT array_agg(rol ORDER BY id) FROM users").Scan(&legacy); err != nil || !slices.Equal(legacy, []string{"admin", "lector", "lector"}) {
		t.Fatalf("roles al revertir: %v, %v", legacy, err)
	}
	up()
}
