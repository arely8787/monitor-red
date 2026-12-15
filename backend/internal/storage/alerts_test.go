package storage

import (
	"strings"
	"testing"
	"time"
)

func TestScanAlertReadsTicketID(t *testing.T) {
	if !strings.Contains(alertColumns, "t.alert_id = alerts.id") {
		t.Fatalf("alertColumns debe incluir el ticket de la alerta: %s", alertColumns)
	}
	started := time.Date(2026, 11, 27, 17, 20, 0, 0, time.UTC)
	ticketID := int64(9)
	row := fakeDeviceRow{values: []any{int64(24), nil, "Router", "caida_disponibilidad", "critico", "abierta", started, nil, nil, &ticketID, nil}}
	alert, err := scanAlert(row)
	if err != nil {
		t.Fatal(err)
	}
	if alert.ID != 24 || alert.State != "abierta" || alert.TicketID == nil || *alert.TicketID != 9 {
		t.Fatalf("columnas desalineadas: %#v", alert)
	}
	withoutTicket, err := scanAlert(fakeDeviceRow{values: []any{int64(25), nil, "Router", "caida_disponibilidad", "critico", "abierta", started, nil, nil, nil, nil}})
	if err != nil {
		t.Fatal(err)
	}
	if withoutTicket.TicketID != nil {
		t.Fatalf("una alerta sin ticket debe tener ticketId nulo: %v", *withoutTicket.TicketID)
	}
}

func TestScanAlertReadsResolution(t *testing.T) {
	started := time.Date(2026, 11, 27, 17, 20, 0, 0, time.UTC)
	resolved := started.Add(time.Minute)
	source := "manual"
	alert, err := scanAlert(fakeDeviceRow{values: []any{int64(24), nil, "Router", "caida_disponibilidad", "critico", "resuelta", started, &resolved, &source, nil, nil}})
	if err != nil {
		t.Fatal(err)
	}
	if alert.Resolution == nil || *alert.Resolution != "manual" || alert.ResolvedAt == nil || !alert.ResolvedAt.Equal(resolved) || alert.TicketID != nil {
		t.Fatalf("columnas desalineadas: %#v", alert)
	}
}

func TestAlertResolutionsRecordSource(t *testing.T) {
	if !strings.Contains(alertColumns, "resolution_source") {
		t.Fatalf("alertColumns debe incluir resolution_source: %s", alertColumns)
	}
	source, err := migrations.ReadFile("migrations/00009_add_alert_resolution_source.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"-- +goose Up", "-- +goose Down", "'automatica', 'manual'", "DROP COLUMN resolution_source"} {
		if !strings.Contains(string(source), want) {
			t.Errorf("la migración 00009 debe contener %q", want)
		}
	}
}
