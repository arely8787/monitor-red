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
	row := fakeDeviceRow{values: []any{int64(24), nil, "Router", "caida_disponibilidad", "critica", "abierta", started, nil, &ticketID}}
	alert, err := scanAlert(row)
	if err != nil {
		t.Fatal(err)
	}
	if alert.ID != 24 || alert.State != "abierta" || alert.TicketID == nil || *alert.TicketID != 9 {
		t.Fatalf("columnas desalineadas: %#v", alert)
	}
	withoutTicket, err := scanAlert(fakeDeviceRow{values: []any{int64(25), nil, "Router", "caida_disponibilidad", "critica", "abierta", started, nil, nil}})
	if err != nil {
		t.Fatal(err)
	}
	if withoutTicket.TicketID != nil {
		t.Fatalf("una alerta sin ticket debe tener ticketId nulo: %v", *withoutTicket.TicketID)
	}
}
