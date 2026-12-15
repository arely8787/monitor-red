package http

import (
	"errors"

	"monitor-red/backend/internal/audit"

	"github.com/gofiber/fiber/v3"
)

type auditHandler struct{ repository audit.Repository }

func (h auditHandler) list(c fiber.Ctx) error {
	var query audit.Query
	var err error
	query.UserID, err = optionalPositiveID(c.Query("usuarioId"), "usuarioId")
	if err != nil {
		return badRequest(err)
	}
	query.Resource = c.Query("recurso")
	switch query.Resource {
	case "", "usuario", "dispositivo", "alerta", "ticket", "enlace", "configuracion", "notificacion_whatsapp":
	default:
		return badRequest(errors.New("recurso inválido"))
	}
	query.ResourceID, err = optionalPositiveID(c.Query("recursoId"), "recursoId")
	if err != nil {
		return badRequest(err)
	}
	if query.ResourceID != nil && query.Resource == "" {
		return badRequest(errors.New("recursoId requiere recurso"))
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
	return ticketPage(c, items, limit, func(entry audit.Entry) int64 { return entry.ID })
}
