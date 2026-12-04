package http

import (
	"encoding/json"
	"errors"
	"strconv"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/notifications"

	"github.com/gofiber/fiber/v3"
)

// registerNotifications deja las rutas abiertas a admin y lector: cada uno
// solo ve y marca su propia bandeja.
func registerNotifications(app *fiber.App, requireSession, protectWrite fiber.Handler, repository notifications.Repository) {
	group := app.Group("/api/notificaciones", requireSession)
	h := notificationHandler{repository: repository}
	group.Get("/", h.list)
	group.Post("/leer-todas", protectWrite, h.markAllRead)
	group.Patch("/:id", protectWrite, h.markRead)
}

// notificationHandler trabaja solo con la bandeja del usuario de la sesión.
type notificationHandler struct{ repository notifications.Repository }

func (h notificationHandler) list(c fiber.Ctx) error {
	user := c.Locals(currentUserKey{}).(auth.User)
	query := notifications.Query{UserID: user.ID}
	switch c.Query("leida") {
	case "":
	case "true":
		query.Read = new(true)
	case "false":
		query.Read = new(false)
	default:
		return badRequest(errors.New("leida debe ser true o false"))
	}
	var err error
	query.Cursor, err = optionalPositiveID(c.Query("cursor"), "cursor")
	if err != nil {
		return badRequest(err)
	}
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		return badRequest(errors.New("limit debe estar entre 1 y 100"))
	}
	query.Limit = limit + 1
	items, unread, err := h.repository.List(c.Context(), query)
	if err != nil {
		return err
	}
	var next *int64
	if len(items) > limit {
		items = items[:limit]
		next = &items[limit-1].ID
	}
	return c.JSON(fiber.Map{"items": items, "nextCursor": next, "noLeidas": unread})
}

func (h notificationHandler) markRead(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return badRequest(errors.New("id de notificación inválido"))
	}
	var input map[string]json.RawMessage
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	if len(input) != 1 || string(input["leida"]) != "true" {
		return badRequest(errors.New(`el cuerpo debe ser {"leida":true}`))
	}
	user := c.Locals(currentUserKey{}).(auth.User)
	result, err := h.repository.MarkRead(c.Context(), user.ID, id)
	if err != nil {
		return err
	}
	return c.JSON(result)
}

func (h notificationHandler) markAllRead(c fiber.Ctx) error {
	user := c.Locals(currentUserKey{}).(auth.User)
	if err := h.repository.MarkAllRead(c.Context(), user.ID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
