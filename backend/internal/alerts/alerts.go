package alerts

import (
	"context"
	"errors"
	"time"
)

const AvailabilityOutage = "caida_disponibilidad"

// Origen de la resolución de una alerta.
const (
	ResolvedAutomatically = "automatica"
	ResolvedManually      = "manual"
)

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
	Resolution *string    `json:"resolucion"`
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
	// Resolve recibe el ID del admin que resuelve, para el aviso.
	Resolve(ctx context.Context, id, actorID int64) (Alert, error)
}
