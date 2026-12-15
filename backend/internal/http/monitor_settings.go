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
	// Thresholds se lee de PostgreSQL en cada llamada.
	Thresholds(context.Context) (monitoring.AlertThresholds, error)
}

type monitorSettingsHandler struct {
	repository monitorSettingsRepository
}

type monitorSettingsResponse struct {
	Interval             string `json:"intervaloMonitoreo"`
	FailureThreshold     int    `json:"umbralFallosAlerta"`
	HighPercent          int    `json:"umbralAltoPct"`
	VeryHighPercent      int    `json:"umbralMuyAltoPct"`
	SamplesToOpen        int    `json:"muestrasUmbral"`
	ResolveMarginPercent int    `json:"margenResolucionPct"`
	SamplesToResolve     int    `json:"muestrasResolucion"`
}

func (h monitorSettingsHandler) respond(c fiber.Ctx, settings monitoring.Settings) error {
	thresholds, err := h.repository.Thresholds(c.Context())
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return c.JSON(monitorSettingsResponse{
		Interval:             settings.Interval.String(),
		FailureThreshold:     settings.FailureThreshold,
		HighPercent:          thresholds.HighPercent,
		VeryHighPercent:      thresholds.VeryHighPercent,
		SamplesToOpen:        thresholds.SamplesToOpen,
		ResolveMarginPercent: thresholds.ResolveMarginPercent,
		SamplesToResolve:     thresholds.SamplesToResolve,
	})
}

func (h monitorSettingsHandler) get(c fiber.Ctx) error {
	settings, _ := h.repository.Snapshot()
	return h.respond(c, settings)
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
	var invalid monitoring.ValidationError
	if errors.As(err, &invalid) {
		return badRequest(err)
	}
	if err != nil {
		return err
	}
	return h.respond(c, settings)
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
		case "umbralAltoPct", "umbralMuyAltoPct", "muestrasUmbral", "margenResolucionPct", "muestrasResolucion":
			var number *int
			if err := json.Unmarshal(value, &number); err != nil || number == nil {
				return patch, errors.New(field + " debe ser un entero")
			}
			target := map[string]**int{
				"umbralAltoPct":       &patch.Thresholds.HighPercent,
				"umbralMuyAltoPct":    &patch.Thresholds.VeryHighPercent,
				"muestrasUmbral":      &patch.Thresholds.SamplesToOpen,
				"margenResolucionPct": &patch.Thresholds.ResolveMarginPercent,
				"muestrasResolucion":  &patch.Thresholds.SamplesToResolve,
			}[field]
			*target = number
		default:
			return patch, errors.New("el cuerpo contiene un campo de configuración desconocido")
		}
	}
	return patch, nil
}
