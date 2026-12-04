package http

import (
	"errors"
	"strconv"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/tickets"

	"github.com/gofiber/fiber/v3"
)

type ticketHandler struct{ repository tickets.Repository }

func (h ticketHandler) list(c fiber.Ctx) error {
	query := tickets.Query{State: c.Query("estado"), Priority: c.Query("prioridad")}
	if query.State != "" && !tickets.ValidState(query.State) {
		return badRequest(errors.New("estado inválido"))
	}
	if query.Priority != "" && !tickets.ValidPriority(query.Priority) {
		return badRequest(errors.New("prioridad inválida"))
	}
	var err error
	query.AssigneeID, err = optionalPositiveID(c.Query("asignadoA"), "asignadoA")
	if err != nil {
		return badRequest(err)
	}
	query.AlertID, err = optionalPositiveID(c.Query("alertId"), "alertId")
	if err != nil {
		return badRequest(err)
	}
	query.Cursor, err = optionalPositiveID(c.Query("cursor"), "cursor")
	if err != nil {
		return badRequest(err)
	}
	limit, err := ticketPageLimit(c)
	if err != nil {
		return badRequest(err)
	}
	query.Limit = limit + 1
	items, err := h.repository.List(c.Context(), query)
	if err != nil {
		return err
	}
	return ticketPage(c, items, limit, func(t tickets.Ticket) int64 { return t.ID })
}

func (h ticketHandler) get(c fiber.Ctx) error {
	id, err := ticketID(c)
	if err != nil {
		return badRequest(err)
	}
	result, err := h.repository.Get(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

func (h ticketHandler) create(c fiber.Ctx) error {
	var input tickets.Create
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	if err := input.Validate(); err != nil {
		return badRequest(err)
	}
	user := c.Locals(currentUserKey{}).(auth.User)
	result, err := h.repository.Create(c.Context(), input, user.ID)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h ticketHandler) update(c fiber.Ctx) error {
	id, err := ticketID(c)
	if err != nil {
		return badRequest(err)
	}
	var input tickets.Changes
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	if err := input.Validate(); err != nil {
		return badRequest(err)
	}
	user := c.Locals(currentUserKey{}).(auth.User)
	result, err := h.repository.Update(c.Context(), id, input, user.ID)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

func (h ticketHandler) listComments(c fiber.Ctx) error {
	id, err := ticketID(c)
	if err != nil {
		return badRequest(err)
	}
	cursor, err := optionalPositiveID(c.Query("cursor"), "cursor")
	if err != nil {
		return badRequest(err)
	}
	limit, err := ticketPageLimit(c)
	if err != nil {
		return badRequest(err)
	}
	var after int64
	if cursor != nil {
		after = *cursor
	}
	items, err := h.repository.ListComments(c.Context(), id, after, limit+1)
	if err != nil {
		return err
	}
	return ticketPage(c, items, limit, func(comment tickets.Comment) int64 { return comment.ID })
}

func (h ticketHandler) addComment(c fiber.Ctx) error {
	id, err := ticketID(c)
	if err != nil {
		return badRequest(err)
	}
	var input struct {
		Text string `json:"texto"`
	}
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	if err := tickets.ValidateComment(&input.Text); err != nil {
		return badRequest(err)
	}
	user := c.Locals(currentUserKey{}).(auth.User)
	comment, err := h.repository.AddComment(c.Context(), id, user.ID, input.Text)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(comment)
}

func ticketID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id de ticket inválido")
	}
	return id, nil
}

func ticketPageLimit(c fiber.Ctx) (int, error) {
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		return 0, errors.New("limit debe estar entre 1 y 100")
	}
	return limit, nil
}

func ticketPage[T any](c fiber.Ctx, items []T, limit int, id func(T) int64) error {
	var next *int64
	if len(items) > limit {
		items = items[:limit]
		value := id(items[limit-1])
		next = &value
	}
	return c.JSON(fiber.Map{"items": items, "nextCursor": next})
}
