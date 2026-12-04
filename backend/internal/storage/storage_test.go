package storage

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Simula un proceso en hora de México: sin el ajuste, pgx devolvería las
// fechas en esa zona y la API respondería "-06:00" en lugar de "Z".
func TestTimestamptzScansAsUTC(t *testing.T) {
	local := time.FixedZone("CST", -6*60*60)

	instant := time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC)
	for _, format := range []int16{pgtype.BinaryFormatCode, pgtype.TextFormatCode} {
		typeMap := pgtype.NewMap()
		typeMap.RegisterType(&pgtype.Type{
			Name: "timestamptz", OID: pgtype.TimestamptzOID,
			Codec: &pgtype.TimestamptzCodec{ScanLocation: local},
		})
		encoded, err := typeMap.Encode(pgtype.TimestamptzOID, format, instant, nil)
		if err != nil {
			t.Fatal(err)
		}

		var withoutFix time.Time
		if err := typeMap.Scan(pgtype.TimestamptzOID, format, encoded, &withoutFix); err != nil {
			t.Fatal(err)
		}
		if withoutFix.Location() != local {
			t.Fatalf("formato %d: la prueba debe partir de una zona local distinta de UTC", format)
		}

		scanTimestamptzAsUTC(typeMap)
		var value time.Time
		var pointer *time.Time
		if err := typeMap.Scan(pgtype.TimestamptzOID, format, encoded, &value); err != nil {
			t.Fatal(err)
		}
		if err := typeMap.Scan(pgtype.TimestamptzOID, format, encoded, &pointer); err != nil {
			t.Fatal(err)
		}
		for _, got := range []time.Time{value, *pointer} {
			raw, _ := json.Marshal(got)
			if got.Location() != time.UTC || !got.Equal(instant) || string(raw) != `"2026-12-04T01:00:00Z"` {
				t.Fatalf("formato %d: %s en %s", format, raw, got.Location())
			}
		}
	}
}
