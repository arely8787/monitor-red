package tickets

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNotFound         = errors.New("ticket no encontrado")
	ErrAssigneeNotFound = errors.New("el responsable no existe")
)

type Ticket struct {
	ID           int64     `json:"id"`
	Title        string    `json:"titulo"`
	Description  string    `json:"descripcion"`
	Priority     string    `json:"prioridad"`
	State        string    `json:"estado"`
	CreatorID    *int64    `json:"creadoPor"`
	CreatorName  *string   `json:"creadoPorNombre"`
	AssigneeID   *int64    `json:"asignadoA"`
	AssigneeName *string   `json:"asignadoNombre"`
	AlertID      *int64    `json:"alertId"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Comment struct {
	ID         int64     `json:"id"`
	TicketID   int64     `json:"ticketId"`
	AuthorID   *int64    `json:"authorId"`
	AuthorName *string   `json:"authorName"`
	Text       string    `json:"texto"`
	CreatedAt  time.Time `json:"createdAt"`
}

// Assignment distinguishes an omitted value from clearing the assignee.
type Assignment struct {
	Present bool
	ID      *int64
}

func (a *Assignment) UnmarshalJSON(raw []byte) error {
	a.Present = true
	return json.Unmarshal(raw, &a.ID)
}

type Create struct {
	Title       string  `json:"titulo"`
	Description string  `json:"descripcion"`
	Priority    *string `json:"prioridad"`
	AssigneeID  *int64  `json:"asignadoA"`
}

type Changes struct {
	Title       *string    `json:"titulo"`
	Description *string    `json:"descripcion"`
	Priority    *string    `json:"prioridad"`
	State       *string    `json:"estado"`
	Assignment  Assignment `json:"asignadoA"`
}

type Query struct {
	State, Priority             string
	AssigneeID, AlertID, Cursor *int64
	Limit                       int
}

type Repository interface {
	List(context.Context, Query) ([]Ticket, error)
	Get(context.Context, int64) (Ticket, error)
	Create(context.Context, Create, int64) (Ticket, error)
	// Update recibe el ID del usuario que hace el cambio, para no avisarle
	// de una asignación a sí mismo.
	Update(context.Context, int64, Changes, int64) (Ticket, error)
	ListComments(context.Context, int64, int64, int) ([]Comment, error)
	AddComment(context.Context, int64, int64, string) (Comment, error)
}

func ValidState(state string) bool {
	return state == "Abierto" || state == "En progreso" || state == "Cerrado"
}
func ValidPriority(priority string) bool {
	return priority == "Alta" || priority == "Media" || priority == "Baja"
}

func validateText(value *string, field string, min, max int) error {
	if value == nil {
		return nil
	}
	*value = strings.TrimSpace(*value)
	count := utf8.RuneCountInString(*value)
	if count < min || count > max || strings.ContainsRune(*value, 0) {
		return errors.New(field + " tiene longitud o contenido inválido")
	}
	return nil
}

func validatePriority(priority *string) error {
	if priority != nil && !ValidPriority(*priority) {
		return errors.New("prioridad inválida")
	}
	return nil
}

func validateAssignee(id *int64) error {
	if id != nil && *id <= 0 {
		return errors.New("asignadoA debe ser un entero positivo o null")
	}
	return nil
}

func (input *Create) Validate() error {
	if err := validateText(&input.Title, "titulo", 1, 200); err != nil {
		return err
	}
	if err := validateText(&input.Description, "descripcion", 0, 5000); err != nil {
		return err
	}
	if err := validatePriority(input.Priority); err != nil {
		return err
	}
	return validateAssignee(input.AssigneeID)
}

func (changes *Changes) Validate() error {
	if changes.Title == nil && changes.Description == nil && changes.Priority == nil && changes.State == nil && !changes.Assignment.Present {
		return errors.New("indica al menos un campo editable")
	}
	if err := validateText(changes.Title, "titulo", 1, 200); err != nil {
		return err
	}
	if err := validateText(changes.Description, "descripcion", 0, 5000); err != nil {
		return err
	}
	if err := validatePriority(changes.Priority); err != nil {
		return err
	}
	if changes.State != nil && !ValidState(*changes.State) {
		return errors.New("estado inválido")
	}
	return validateAssignee(changes.Assignment.ID)
}

func ValidateComment(text *string) error { return validateText(text, "texto", 1, 3000) }
