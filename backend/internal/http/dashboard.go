package http

import (
	"time"

	"monitor-red/backend/internal/dashboard"

	"github.com/gofiber/fiber/v3"
)

type dashboardHandler struct {
	repository dashboard.Repository
	now        func() time.Time
}

func (h dashboardHandler) summary(c fiber.Ctx) error {
	period, err := dashboard.ParsePeriod(c.Query("periodo"))
	if err != nil {
		return badRequest(err)
	}
	now := time.Now
	if h.now != nil {
		now = h.now
	}
	starts, end := dashboard.Window(period, now())
	snapshot, err := h.repository.Snapshot(c.Context(), starts, end)
	if err != nil {
		return err
	}
	return c.JSON(dashboard.Build(period, starts, end, snapshot))
}
