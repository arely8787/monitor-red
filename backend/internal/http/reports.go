package http

import (
	"errors"
	"strconv"
	"time"

	"monitor-red/backend/internal/reports"

	"github.com/gofiber/fiber/v3"
)

type reportHandler struct {
	repository reports.Repository
	now        func() time.Time
}

func (h reportHandler) get(c fiber.Ctx) error {
	clock := time.Now
	if h.now != nil {
		clock = h.now
	}
	// Una sola hora actual por petición: es el corte de las alertas abiertas.
	now := clock().UTC().Truncate(time.Millisecond)

	query, err := reportRange(c, now)
	if err != nil {
		return badRequest(err)
	}
	if query.DeviceID, err = optionalPositiveID(c.Query("deviceId"), "deviceId"); err != nil {
		return badRequest(err)
	}

	format := c.Query("formato", "json")
	switch format {
	case "json":
	case "csv":
		data, err := h.repository.Load(c.Context(), query)
		if err != nil {
			return err
		}
		c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
		c.Set(fiber.HeaderContentDisposition, `attachment; filename="`+reports.Filename(query.From, query.Until)+`"`)
		return c.Send(reports.CSV(reports.Incidents(data.Alerts, query.From, query.Until)))
	default:
		return badRequest(errors.New("formato debe ser json o csv"))
	}

	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		return badRequest(errors.New("limit debe estar entre 1 y 100"))
	}
	if query.Cursor, err = optionalPositiveID(c.Query("cursor"), "cursor"); err != nil {
		return badRequest(err)
	}
	data, err := h.repository.Load(c.Context(), query)
	if errors.Is(err, reports.ErrCursorNotFound) {
		return badRequest(err)
	}
	if err != nil {
		return err
	}
	return c.JSON(reports.Build(query, data, limit))
}

// reportRange valida desde y hasta. hasta se recorta a la hora actual y
// ambas fechas se truncan a milisegundos, la precisión del cálculo.
func reportRange(c fiber.Ctx, now time.Time) (reports.Query, error) {
	var query reports.Query
	from, err := queryTime(c, "desde")
	if err != nil {
		return query, err
	}
	until, err := queryTime(c, "hasta")
	if err != nil {
		return query, err
	}
	query.Until = now
	if until != nil && until.Before(now) {
		query.Until = until.UTC().Truncate(time.Millisecond)
	}
	query.From = query.Until.Add(-reports.DefaultRange)
	if from != nil {
		query.From = from.UTC().Truncate(time.Millisecond)
	}
	if !query.From.Before(query.Until) {
		return query, errors.New("desde debe ser anterior a hasta")
	}
	if query.Until.Sub(query.From) > reports.MaxRange {
		return query, errors.New("el rango no puede pasar de 92 días")
	}
	return query, nil
}
