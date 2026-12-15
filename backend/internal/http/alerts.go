package http

import (
	"errors"
	"strconv"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/auth"

	"github.com/gofiber/fiber/v3"
)

type alertHandler struct{ repository alerts.Repository }

func (h alertHandler) list(c fiber.Ctx) error   { return h.listFiltered(c, false) }
func (h alertHandler) active(c fiber.Ctx) error { return h.listFiltered(c, true) }

func (h alertHandler) listFiltered(c fiber.Ctx, activeOnly bool) error {
	query := alerts.Query{Severity: c.Query("severidad"), State: c.Query("estado")}
	if query.Severity != "" && !alerts.ValidLevel(query.Severity) {
		return badRequest(errors.New("severidad inválida: usa bajo, medio o critico"))
	}
	switch query.State {
	case "", "abierta", "resuelta":
	default:
		return badRequest(errors.New("estado inválido"))
	}
	if activeOnly {
		if query.State == "resuelta" {
			return badRequest(errors.New("la ruta de activas solo admite el estado abierta"))
		}
		query.State = "abierta"
	}
	var err error
	query.DeviceID, err = optionalPositiveID(c.Query("deviceId"), "deviceId")
	if err != nil {
		return badRequest(err)
	}
	query.Cursor, err = optionalPositiveID(c.Query("cursor"), "cursor")
	if err != nil {
		return badRequest(err)
	}
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		return badRequest(errors.New("limit debe estar entre 1 y 100"))
	}
	query.Limit = limit + 1
	items, err := h.repository.List(c.Context(), query)
	if err != nil {
		return err
	}
	var next *int64
	if len(items) > limit {
		items = items[:limit]
		next = &items[limit-1].ID
	}
	return c.JSON(fiber.Map{"items": items, "nextCursor": next})
}

func (h alertHandler) get(c fiber.Ctx) error {
	id, err := alertID(c)
	if err != nil {
		return badRequest(err)
	}
	result, err := h.repository.Get(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

func (h alertHandler) resolve(c fiber.Ctx) error {
	id, err := alertID(c)
	if err != nil {
		return badRequest(err)
	}
	var input struct {
		State string `json:"estado"`
	}
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	if input.State != "resuelta" {
		return badRequest(errors.New("el estado solicitado debe ser resuelta"))
	}
	user := c.Locals(currentUserKey{}).(auth.User)
	result, err := h.repository.Resolve(c.Context(), id, user.ID)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

func alertID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id de alerta inválido")
	}
	return id, nil
}

func optionalPositiveID(value, name string) (*int64, error) {
	if value == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return nil, errors.New(name + " debe ser un entero positivo")
	}
	return &id, nil
}
