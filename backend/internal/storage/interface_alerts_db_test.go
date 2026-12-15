package storage

import (
	"context"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/notifications"
)

// Muestras de ejemplo con interfaces arriba y caídas.
func TestInterfaceAlertsOpenAndResolve(t *testing.T) {
	pool := testDatabase(t)
	seedUsers(t, pool)
	ctx := context.Background()
	var target devices.ProbeTarget
	if err := pool.QueryRow(ctx, `INSERT INTO devices(nombre,ip,tipo,metodo) VALUES('R1','192.0.2.1','router','restconf')
RETURNING id,updated_at`).Scan(&target.DeviceID, &target.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	store := NewDeviceStore(pool, nil)
	at := target.UpdatedAt
	// estados: nombre → "admin/oper"; tipo ethernetCsmacd salvo Loopback0.
	record := func(states map[string]string) {
		t.Helper()
		at = at.Add(15 * time.Second)
		ok, code := true, "ok"
		sample := monitoring.AvailabilitySample{DeviceID: target.DeviceID, SampledAt: at, Available: &ok, DiagnosticCode: &code}
		if states != nil {
			sample.Interfaces = make([]monitoring.Interface, 0, len(states))
			for _, name := range []string{"Gi1", "Gi2", "Gi3", "Loopback0"} {
				state, found := states[name]
				if !found {
					continue
				}
				admin, oper, _ := strings.Cut(state, "/")
				kind := "ethernetCsmacd"
				if name == "Loopback0" {
					kind = "softwareLoopback"
				}
				sample.Interfaces = append(sample.Interfaces, monitoring.Interface{Name: name, Type: kind, AdminStatus: &admin, OperStatus: &oper})
			}
		}
		if err := store.RecordAvailability(ctx, target, sample, "online", 3); err != nil {
			t.Fatal(err)
		}
	}
	openIfaces := func() map[string]bool {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT interfaz FROM alerts WHERE tipo=$1 AND estado='abierta'`, alerts.InterfaceDown)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		open := make(map[string]bool)
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatal(err)
			}
			open[name] = true
		}
		return open
	}
	assertOpen := func(step string, want ...string) {
		t.Helper()
		got := openIfaces()
		if len(got) != len(want) {
			t.Fatalf("%s: abiertas %v, se esperaban %v", step, got, want)
		}
		for _, name := range want {
			if !got[name] {
				t.Fatalf("%s: abiertas %v, se esperaban %v", step, got, want)
			}
		}
	}

	// Gi3 nunca estuvo arriba; la primera muestra no tiene con qué comparar.
	record(map[string]string{"Gi1": "up/up", "Gi2": "up/up", "Gi3": "up/down", "Loopback0": "up/up"})
	assertOpen("primera muestra")
	record(nil) // muestra sin interfaces: no cuenta
	// Gi1 se cae; Gi2 se apaga a propósito; la loopback no es física.
	record(map[string]string{"Gi1": "up/lowerLayerDown", "Gi2": "down/down", "Gi3": "up/down", "Loopback0": "up/down"})
	assertOpen("Gi1 caída", "Gi1")
	record(map[string]string{"Gi1": "up/down", "Gi2": "down/down", "Gi3": "up/down"})
	assertOpen("sigue caída, no duplica", "Gi1")

	var alertID int64
	var level, ticketPriority, ticketTitle string
	if err := pool.QueryRow(ctx, `SELECT a.id,a.severidad,t.prioridad,t.titulo FROM alerts a JOIN tickets t ON t.alert_id=a.id
WHERE a.tipo=$1`, alerts.InterfaceDown).Scan(&alertID, &level, &ticketPriority, &ticketTitle); err != nil {
		t.Fatal(err)
	}
	if level != alerts.LevelMedium || ticketPriority != "Media" || ticketTitle != "Interfaz caída · Gi1 · R1" {
		t.Fatalf("alerta de nivel medio con ticket Media: %s %s %q", level, ticketPriority, ticketTitle)
	}
	inbox := inboxOf(t, pool)
	if len(inbox) != 2 || inbox[0].kind != notifications.AlertOpened || inbox[0].title != "Alerta de nivel medio: R1" ||
		inbox[0].msg != "La interfaz Gi1 dejó de funcionar (estado lowerLayerDown). Se abrió el ticket #1." {
		t.Fatalf("aviso de apertura: %+v", inbox)
	}
	alert, err := NewAlertStore(pool).Get(ctx, alertID)
	if err != nil || alert.Interface == nil || *alert.Interface != "Gi1" {
		t.Fatalf("la API devuelve la interfaz: %+v, %v", alert, err)
	}

	// Vuelve con la primera muestra buena.
	record(map[string]string{"Gi1": "up/up", "Gi2": "down/down", "Gi3": "up/down"})
	assertOpen("Gi1 volvió")
	resolved := inboxOf(t, pool)[2:]
	if len(resolved) != 2 || resolved[0].kind != notifications.AlertResolved || resolved[0].msg != "La interfaz Gi1 volvió a funcionar." {
		t.Fatalf("aviso de resolución: %+v", resolved)
	}

	// Gi2 se enciende y luego se cae: ahora sí alerta. Gi1 se cae otra vez: nueva alerta.
	record(map[string]string{"Gi1": "up/up", "Gi2": "up/up", "Gi3": "up/down"})
	record(map[string]string{"Gi1": "up/down", "Gi2": "up/down", "Gi3": "up/down"})
	assertOpen("dos caídas", "Gi1", "Gi2")

	// El índice impide dos alertas abiertas de la misma interfaz.
	if _, err := pool.Exec(ctx, `INSERT INTO alerts(device_id,dispositivo,tipo,severidad,interfaz) VALUES ($1,'R1',$2,'medio','Gi1')`,
		target.DeviceID, alerts.InterfaceDown); err == nil {
		t.Fatal("el índice único debía rechazar la alerta duplicada")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO alerts(device_id,dispositivo,tipo,severidad) VALUES ($1,'R1',$2,'medio')`,
		target.DeviceID, alerts.InterfaceDown); err == nil {
		t.Fatal("una alerta interfaz_caida sin interfaz debía rechazarse")
	}
}
