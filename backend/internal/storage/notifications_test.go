package storage

import (
	"strings"
	"testing"
	"time"
)

func TestScanNotificationColumns(t *testing.T) {
	if got := strings.Count(notificationColumns, ",") + 1; got != 10 {
		t.Fatalf("notificationColumns trae %d columnas: %s", got, notificationColumns)
	}
	created := time.Date(2026, 12, 4, 0, 58, 0, 0, time.UTC)
	kind, alertID, ticketID, level, sent := "alerta_abierta", int64(24), int64(31), "medio", "enviado"
	n, err := scanNotification(fakeDeviceRow{values: []any{int64(37), &kind, "Alerta crítica: R1", "El equipo dejó de responder.", false, &alertID, &ticketID, created, &level, &sent}})
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != 37 || n.Type == nil || *n.Type != kind || n.Title != "Alerta crítica: R1" || n.Read ||
		n.AlertID == nil || *n.AlertID != 24 || n.TicketID == nil || *n.TicketID != 31 || !n.CreatedAt.Equal(created) ||
		n.Severity == nil || *n.Severity != level || n.WhatsApp == nil || *n.WhatsApp != sent {
		t.Fatalf("columnas desalineadas: %#v", n)
	}
	legacy, err := scanNotification(fakeDeviceRow{values: []any{int64(1), nil, "Vieja", "", true, nil, nil, created, nil, nil}})
	if err != nil {
		t.Fatal(err)
	}
	if legacy.Type != nil || legacy.Severity != nil || legacy.WhatsApp != nil || legacy.AlertID != nil || legacy.TicketID != nil || !legacy.Read {
		t.Fatalf("una fila anterior debe dar tipo, alertId y ticketId nulos: %#v", legacy)
	}
}

func TestNotificationMigration(t *testing.T) {
	source, err := migrations.ReadFile("migrations/00013_add_notification_links.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"-- +goose Up", "-- +goose Down",
		"'alerta_abierta', 'alerta_resuelta', 'ticket_asignado'",
		"REFERENCES alerts(id) ON DELETE SET NULL",
		"REFERENCES tickets(id) ON DELETE SET NULL",
		"(user_id, id DESC)",
		"DROP COLUMN tipo",
	} {
		if !strings.Contains(string(source), want) {
			t.Errorf("la migración 00013 debe contener %q", want)
		}
	}
}
