package http

import (
	"context"
	"encoding/json"
	"errors"

	"monitor-red/backend/internal/monitoring"

	"github.com/gofiber/fiber/v3"
)

type monitorSettingsRepository interface {
	monitoring.SettingsSource
	Patch(context.Context, monitoring.SettingsPatch) (monitoring.Settings, error)
}

type monitorSettingsHandler struct {
	repository monitorSettingsRepository
}

type monitorSettingsResponse struct {
	Interval         string `json:"intervaloMonitoreo"`
	FailureThreshold int    `json:"umbralFallosAlerta"`
}

func respondMonitorSettings(c fiber.Ctx, settings monitoring.Settings) error {
	c.Set("Cache-Control", "no-store")
	return c.JSON(monitorSettingsResponse{
		Interval:         settings.Interval.String(),
		FailureThreshold: settings.FailureThreshold,
	})
}

func (h monitorSettingsHandler) get(c fiber.Ctx) error {
	settings, _ := h.repository.Snapshot()
	return respondMonitorSettings(c, settings)
}

func (h monitorSettingsHandler) patch(c fiber.Ctx) error {
	var fields map[string]json.RawMessage
	if err := jsonBody(c, &fields); err != nil {
		return err
	}
	patch, err := parseMonitorSettingsPatch(fields)
	if err != nil {
		return badRequest(err)
	}
	settings, err := h.repository.Patch(c.Context(), patch)
	if err != nil {
		return err
	}
	return respondMonitorSettings(c, settings)
}

func parseMonitorSettingsPatch(fields map[string]json.RawMessage) (monitoring.SettingsPatch, error) {
	var patch monitoring.SettingsPatch
	if len(fields) == 0 {
		return patch, errors.New("envía al menos un ajuste de monitoreo")
	}
	for field, value := range fields {
		switch field {
		case "intervaloMonitoreo":
			var raw *string
			if err := json.Unmarshal(value, &raw); err != nil || raw == nil {
				return patch, errors.New("intervaloMonitoreo debe ser una duración en texto")
			}
			interval, err := monitoring.ParseInterval(*raw)
			if err != nil {
				return patch, err
			}
			patch.Interval = &interval
		case "umbralFallosAlerta":
			if err := json.Unmarshal(value, &patch.FailureThreshold); err != nil || patch.FailureThreshold == nil {
				return patch, errors.New("umbralFallosAlerta debe ser un entero")
			}
			if err := monitoring.ValidateFailureThreshold(*patch.FailureThreshold); err != nil {
				return patch, err
			}
		default:
			return patch, errors.New("el cuerpo contiene un campo de configuración desconocido")
		}
	}
	return patch, nil
}
