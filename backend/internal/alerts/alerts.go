package alerts

import (
	"context"
	"errors"
	"time"
)

const AvailabilityOutage = "caida_disponibilidad"

var ErrNotFound = errors.New("alerta no encontrada")

type Alert struct {
	ID         int64      `json:"id"`
	DeviceID   *int64     `json:"deviceId"`
	Device     string     `json:"dispositivo"`
	Type       string     `json:"tipo"`
	Severity   string     `json:"severidad"`
	State      string     `json:"estado"`
	StartedAt  time.Time  `json:"inicio"`
	ResolvedAt *time.Time `json:"resolvedAt"`
	TicketID   *int64     `json:"ticketId"`
}

type Query struct {
	DeviceID *int64
	Severity string
	State    string
	Cursor   *int64
	Limit    int
}

type Repository interface {
	List(context.Context, Query) ([]Alert, error)
	Get(context.Context, int64) (Alert, error)
	Resolve(context.Context, int64) (Alert, error)
}
