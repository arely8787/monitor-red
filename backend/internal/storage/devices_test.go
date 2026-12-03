package storage

import (
	"strings"
	"testing"
	"time"
)

type fakeDeviceRow struct{ values []any }

func (r fakeDeviceRow) Scan(dest ...any) error {
	for i, value := range r.values {
		switch target := dest[i].(type) {
		case *int64:
			*target = value.(int64)
		case *string:
			*target = value.(string)
		case *int:
			*target = value.(int)
		case *bool:
			*target = value.(bool)
		case *time.Time:
			*target = value.(time.Time)
		case *[]byte:
			if value != nil {
				*target = value.([]byte)
			}
		case **int64:
			*target = nil
			if value != nil {
				*target = value.(*int64)
			}
		case **string:
			*target = nil
			if value != nil {
				*target = value.(*string)
			}
		case **time.Time:
			*target = nil
			if value != nil {
				*target = value.(*time.Time)
			}
		}
	}
	return nil
}

func TestDeviceColumns(t *testing.T) {
	if !strings.Contains(deviceColumns, "ubicacion, descripcion, estado") {
		t.Fatalf("deviceColumns debe seleccionar descripcion: %s", deviceColumns)
	}
	if strings.Contains(deviceColumns, "—") || strings.Contains(deviceColumns, "COALESCE(NULLIF(fabricante") {
		t.Fatalf("fabricante y modelo vacíos deben devolverse como cadena vacía: %s", deviceColumns)
	}
	row := fakeDeviceRow{values: []any{
		int64(7), "Router", "10.0.0.1", "router", "Sala", "Borde norte", "online", "ping",
		"Cisco", "CSR1000v", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 443, "", false, nil,
	}}
	item, err := scanDevice(row)
	if err != nil {
		t.Fatal(err)
	}
	if item.Descripcion != "Borde norte" || item.Ubicacion != "Sala" || item.Estado != "online" {
		t.Fatalf("columnas desalineadas: %#v", item)
	}
}
