// Package notifications define la bandeja de notificaciones de cada usuario.
// El servidor las crea en la misma transacción que el evento que avisan.
package notifications

import (
	"context"
	"errors"
	"time"
)

// Tipos de notificación.
const (
	AlertOpened    = "alerta_abierta"
	AlertResolved  = "alerta_resuelta"
	TicketAssigned = "ticket_asignado"
)

// ErrNotFound también cubre las notificaciones de otro usuario, para no
// revelar qué IDs existen.
var ErrNotFound = errors.New("notificación no encontrada")

type Notification struct {
	ID        int64     `json:"id"`
	Type      *string   `json:"tipo"`
	Title     string    `json:"titulo"`
	Message   string    `json:"mensaje"`
	Read      bool      `json:"leida"`
	AlertID   *int64    `json:"alertId"`
	TicketID  *int64    `json:"ticketId"`
	CreatedAt time.Time `json:"createdAt"`
	// Severity es el nivel de la alerta vinculada (bajo, medio o critico);
	// null si no hay alerta o se eliminó.
	Severity *string `json:"severidad"`
	// WhatsApp es el estado del mensaje de este mismo aviso al mismo usuario
	// (pendiente, enviado o fallido); null si no se le mandó o ya no está en el
	// historial.
	WhatsApp *string `json:"whatsapp"`
}

type Query struct {
	UserID int64
	Read   *bool
	Cursor *int64
	Limit  int
}

type Repository interface {
	// List devuelve una página de la bandeja y el total sin leer del usuario.
	List(context.Context, Query) ([]Notification, int, error)
	MarkRead(ctx context.Context, userID, id int64) (Notification, error)
	MarkAllRead(ctx context.Context, userID int64) error
}
