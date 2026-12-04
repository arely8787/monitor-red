package http

import (
	"errors"
	"strconv"
	"time"

	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/topology"

	"github.com/gofiber/fiber/v3"
)

type topologyHandler struct {
	repository topology.Repository
	settings   monitoring.SettingsSource
	now        func() time.Time
}

func (h topologyHandler) sampleMaxAge() time.Duration {
	settings, _ := h.settings.Snapshot()
	return topology.StaleIntervals * settings.Interval
}

func (h topologyHandler) clock() time.Time {
	if h.now != nil {
		return h.now()
	}
	return time.Now().UTC()
}

func (h topologyHandler) get(c fiber.Ctx) error {
	nodes, links, observations, err := h.repository.Snapshot(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(topology.Build(nodes, links, observations, h.clock(), h.sampleMaxAge()))
}

func (h topologyHandler) create(c fiber.Ctx) error {
	var input topology.Input
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	if _, _, err := topology.Validate(input); err != nil {
		return badRequest(err)
	}
	link, observations, err := h.repository.Create(c.Context(), input)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(topology.BuildLink(link, observations, h.clock(), h.sampleMaxAge()))
}

func (h topologyHandler) remove(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return badRequest(errors.New("id de enlace inválido"))
	}
	if err := h.repository.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
