package http

import (
	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"

	"github.com/gofiber/fiber/v3"
)

type Connectivity struct {
	targets devices.ProbeTargets
	prober  *monitoring.Prober
}

func NewConnectivity(targets devices.ProbeTargets, prober *monitoring.Prober) *Connectivity {
	return &Connectivity{targets: targets, prober: prober}
}

func (h *Connectivity) test(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(err)
	}
	target, err := h.targets.ProbeTarget(c.Context(), id)
	if err != nil {
		return err
	}
	result := h.prober.Test(c.Context(), target)
	if result.Code == "busy" {
		c.Status(fiber.StatusTooManyRequests)
	}
	return c.JSON(result)
}

func hideRESTCONFUsername(c fiber.Ctx, device *devices.Device) {
	user, ok := c.Locals(currentUserKey{}).(auth.User)
	if device.RESTCONF != nil && (!ok || !auth.Can(user.Role, auth.ViewRESTCONFUsername)) {
		settings := *device.RESTCONF
		settings.Username = ""
		device.RESTCONF = &settings
	}
}
