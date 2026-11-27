package http

import (
	"errors"
	"strconv"
	"time"

	"monitor-red/backend/internal/monitoring"

	"github.com/gofiber/fiber/v3"
)

type availabilityHandler struct{ reader monitoring.AvailabilityReader }

func (h availabilityHandler) current(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(err)
	}
	state, err := h.reader.CurrentAvailability(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(state)
}

func (h availabilityHandler) latest(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(err)
	}
	state, err := h.reader.CurrentAvailability(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(state.Latest)
}

func (h availabilityHandler) history(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(err)
	}
	limit, err := strconv.Atoi(c.Query("limit", "100"))
	if err != nil || limit < 1 || limit > 500 {
		return badRequest(errors.New("limit debe estar entre 1 y 500"))
	}
	from, err := queryTime(c, "desde")
	if err != nil {
		return badRequest(err)
	}
	until, err := queryTime(c, "hasta")
	if err != nil {
		return badRequest(err)
	}
	if from != nil && until != nil && !until.After(*from) {
		return badRequest(errors.New("hasta debe ser posterior a desde"))
	}
	items, err := h.reader.AvailabilityHistory(c.Context(), id, monitoring.HistoryQuery{From: from, Until: until, Limit: limit})
	if err != nil {
		return err
	}
	return c.JSON(items)
}

func queryTime(c fiber.Ctx, name string) (*time.Time, error) {
	value := c.Query(name)
	if value == "" {
		return nil, nil
	}
	timestamp, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, errors.New(name + " debe ser una fecha RFC3339")
	}
	return &timestamp, nil
}
