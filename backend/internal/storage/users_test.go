package storage

import (
	"testing"
	"time"
)

func TestScanUserReadsCreatedAtInUTC(t *testing.T) {
	mexico := time.FixedZone("CST", -6*60*60)
	row := fakeDeviceRow{values: []any{
		int64(1), "admin@example.test", "Admin", []string{"admin"}, true, time.Date(2026, 11, 27, 11, 20, 0, 0, mexico), int64(3),
		new("+527711234567"), true,
	}}
	user, err := scanUser(row)
	if err != nil {
		t.Fatal(err)
	}
	if user.Version != 3 || !user.Active || user.Phone == nil || *user.Phone != "+527711234567" || !user.WhatsApp {
		t.Fatalf("columnas desalineadas: %#v", user)
	}
	if user.CreatedAt.Location() != time.UTC || !user.CreatedAt.Equal(time.Date(2026, 11, 27, 17, 20, 0, 0, time.UTC)) {
		t.Fatalf("createdAt = %v, se esperaba UTC", user.CreatedAt)
	}
}
