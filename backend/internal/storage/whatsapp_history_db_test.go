package storage

import (
	"io/fs"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// La migración 00020 crea el historial con sus valores por defecto,
// restricciones e índices, conserva lo enviado si se borra la alerta o el
// usuario, y se puede revertir y volver a aplicar.
func TestNotificacionesWhatsappMigration(t *testing.T) {
	pool := testDatabase(t)
	ctx := t.Context()
	seedUsers(t, pool)
	var alertID int64
	if err := pool.QueryRow(ctx, `INSERT INTO alerts(dispositivo,tipo,severidad) VALUES ('R1','caida_disponibilidad','critico') RETURNING id`).Scan(&alertID); err != nil {
		t.Fatal(err)
	}
	insert := func(alerta any, usuario any, nivel, telefono string) error {
		_, err := pool.Exec(ctx, `INSERT INTO notificaciones_whatsapp(alerta_id,usuario_id,telefono,nivel,descripcion,recomendacion,mensaje,parametros)
VALUES ($1,$2,$3,$4,'El dispositivo no responde.','Verifica la alimentación.','🔴 Alerta CRÍTICA — monitor-red','["🔴 Crítico","R1"]')`,
			alerta, usuario, telefono, nivel)
		return err
	}

	if err := insert(alertID, 1, "critico", "+527711234567"); err != nil {
		t.Fatal(err)
	}
	var estadoEnvio, estadoAtencion, nota string
	var intentos int
	var enviadoEn *time.Time
	var creado, actualizado, siguiente time.Time
	if err := pool.QueryRow(ctx, `SELECT estado_envio,estado_atencion,nota,intentos,enviado_en,creado_en,actualizado_en,siguiente_intento
FROM notificaciones_whatsapp`).Scan(&estadoEnvio, &estadoAtencion, &nota, &intentos, &enviadoEn, &creado, &actualizado, &siguiente); err != nil {
		t.Fatal(err)
	}
	if estadoEnvio != "pendiente" || estadoAtencion != "sin_revisar" || nota != "" || intentos != 0 || enviadoEn != nil ||
		creado.IsZero() || actualizado.IsZero() || siguiente.IsZero() {
		t.Fatalf("valores por defecto inesperados: %s %s %q %d %v", estadoEnvio, estadoAtencion, nota, intentos, enviadoEn)
	}

	// Permitidos: el aviso estable de la misma alerta, otro destinatario y
	// mensajes de prueba sin alerta (pueden repetirse).
	for _, ok := range []struct {
		alerta  any
		usuario any
		nivel   string
	}{{alertID, 1, "estable"}, {alertID, 2, "critico"}, {nil, 1, "estable"}, {nil, 1, "estable"}} {
		if err := insert(ok.alerta, ok.usuario, ok.nivel, "+527711234567"); err != nil {
			t.Fatalf("%+v debía aceptarse: %v", ok, err)
		}
	}
	// Rechazados por las restricciones.
	rejected := map[string]func() error{
		"aviso duplicado":     func() error { return insert(alertID, 1, "critico", "+527711234567") },
		"nivel viejo":         func() error { return insert(nil, 1, "critica", "+527711234567") },
		"teléfono sin E.164":  func() error { return insert(nil, 1, "bajo", "7711234567") },
		"usuario inexistente": func() error { return insert(nil, 99, "bajo", "+527711234567") },
		"estado de envío": func() error {
			_, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET estado_envio='entregado' WHERE id=1`)
			return err
		},
		"enviado sin fecha": func() error {
			_, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET estado_envio='enviado' WHERE id=1`)
			return err
		},
		"fecha sin enviar": func() error {
			_, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET enviado_en=now() WHERE id=1`)
			return err
		},
		"estado de atención": func() error {
			_, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET estado_atencion='cerrada' WHERE id=1`)
			return err
		},
		"nota muy larga": func() error {
			_, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET nota=repeat('x',2001) WHERE id=1`)
			return err
		},
		"parámetros no arreglo": func() error {
			_, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET parametros='{}' WHERE id=1`)
			return err
		},
		"intentos negativos": func() error {
			_, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp SET intentos=-1 WHERE id=1`)
			return err
		},
	}
	for name, try := range rejected {
		if try() == nil {
			t.Errorf("%s: la base debía rechazarlo", name)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE notificaciones_whatsapp
SET estado_envio='enviado', enviado_en=now(), intentos=1, id_externo='wamid.prueba', estado_atencion='atendida', nota='Revisado'
WHERE id=1`); err != nil {
		t.Fatalf("un envío correcto debía aceptarse: %v", err)
	}

	// Borrar la alerta o el usuario conserva el historial sin enlace.
	if _, err := pool.Exec(ctx, `DELETE FROM alerts WHERE id=$1`, alertID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	var total, sinAlerta, sinUsuario int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE alerta_id IS NULL), count(*) FILTER (WHERE usuario_id IS NULL)
FROM notificaciones_whatsapp`).Scan(&total, &sinAlerta, &sinUsuario); err != nil || total != 5 || sinAlerta != 5 || sinUsuario != 1 {
		t.Fatalf("historial tras borrar alerta y usuario: total=%d sinAlerta=%d sinUsuario=%d %v", total, sinAlerta, sinUsuario, err)
	}

	var indexes int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_indexes WHERE tablename='notificaciones_whatsapp' AND indexname = ANY($1)`,
		[]string{"notificaciones_whatsapp_creado_en_idx", "notificaciones_whatsapp_usuario_idx", "notificaciones_whatsapp_nivel_idx",
			"notificaciones_whatsapp_estado_envio_idx", "notificaciones_whatsapp_aviso_key"}).Scan(&indexes); err != nil || indexes != 5 {
		t.Fatalf("faltan índices: %d, %v", indexes, err)
	}

	// Down y Up de nuevo.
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
	for _, step := range []struct {
		version int64
		exists  bool
	}{{19, false}, {20, true}} {
		move := provider.UpTo
		if !step.exists {
			move = provider.DownTo
		}
		if _, err := move(ctx, step.version); err != nil {
			t.Fatalf("migración hacia %d: %v", step.version, err)
		}
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass('notificaciones_whatsapp') IS NOT NULL`).Scan(&exists); err != nil || exists != step.exists {
			t.Fatalf("versión %d: tabla existe=%t, %v", step.version, exists, err)
		}
	}
}
