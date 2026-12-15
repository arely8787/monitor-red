package http

import (
	"encoding/json"
	"errors"
	"strconv"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/whatsapp"

	"github.com/gofiber/fiber/v3"
)

// whatsAppRepository reúne el historial y los ajustes.
type whatsAppRepository interface {
	whatsapp.Registros
	whatsapp.EditorAjustes
}

// registerWhatsApp expone el historial: el admin ve, edita y elimina todo; el
// lector solo ve y edita lo suyo. Los ajustes son solo del admin y, como los
// del monitoreo, piden la cabecera anti-CSRF también en el GET.
func registerWhatsApp(app *fiber.App, requireSession, protectWrite fiber.Handler, repository whatsAppRepository) {
	group := app.Group("/api/notificaciones-whatsapp", requireSession)
	h := whatsAppHandler{repository: repository}
	group.Get("/", h.list)
	group.Post("/prueba", protectWrite, h.test)
	group.Get("/:id", h.get)
	group.Patch("/:id", protectWrite, h.update)
	group.Delete("/:id", adminOnly, protectWrite, h.remove)

	app.Get("/api/configuracion/whatsapp", requireSession, adminOnly, protectWrite, h.settings)
	app.Patch("/api/configuracion/whatsapp", requireSession, adminOnly, protectWrite, h.updateSettings)
}

type whatsAppHandler struct{ repository whatsAppRepository }

// whatsAppOwner es nil solo para el admin; cualquier otro rol queda limitado a
// sus propias filas.
func whatsAppOwner(c fiber.Ctx) *int64 {
	user := c.Locals(currentUserKey{}).(auth.User)
	if user.Role == auth.Admin {
		return nil
	}
	return &user.ID
}

func (h whatsAppHandler) list(c fiber.Ctx) error {
	query := whatsapp.Consulta{
		Propietario: whatsAppOwner(c),
		Nivel:       c.Query("nivel"), EstadoEnvio: c.Query("estadoEnvio"), EstadoAtencion: c.Query("estadoAtencion"),
	}
	if query.Nivel != "" && !whatsapp.NivelValido(query.Nivel) {
		return badRequest(errors.New("nivel inválido: usa bajo, medio, critico o estable"))
	}
	if query.EstadoEnvio != "" && !whatsapp.EstadoEnvioValido(query.EstadoEnvio) {
		return badRequest(errors.New("estadoEnvio inválido: usa pendiente, enviado o fallido"))
	}
	if query.EstadoAtencion != "" && !whatsapp.EstadoAtencionValido(query.EstadoAtencion) {
		return badRequest(errors.New("estadoAtencion inválido: usa sin_revisar, en_revision o atendida"))
	}
	var err error
	if query.Desde, err = queryTime(c, "desde"); err != nil {
		return badRequest(err)
	}
	if query.Hasta, err = queryTime(c, "hasta"); err != nil {
		return badRequest(err)
	}
	if query.Desde != nil && query.Hasta != nil && query.Desde.After(*query.Hasta) {
		return badRequest(errors.New("desde no puede ser posterior a hasta"))
	}
	if query.DeviceID, err = optionalPositiveID(c.Query("deviceId"), "deviceId"); err != nil {
		return badRequest(err)
	}
	if query.UsuarioID, err = optionalPositiveID(c.Query("usuarioId"), "usuarioId"); err != nil {
		return badRequest(err)
	}
	if query.Cursor, err = optionalPositiveID(c.Query("cursor"), "cursor"); err != nil {
		return badRequest(err)
	}
	limit, err := ticketPageLimit(c)
	if err != nil {
		return badRequest(err)
	}
	query.Limite = limit + 1
	items, err := h.repository.Listar(c.Context(), query)
	if err != nil {
		return err
	}
	return ticketPage(c, items, limit, func(r whatsapp.Registro) int64 { return r.ID })
}

func (h whatsAppHandler) get(c fiber.Ctx) error {
	id, err := whatsAppID(c)
	if err != nil {
		return err
	}
	item, err := h.repository.Obtener(c.Context(), id, whatsAppOwner(c))
	if err != nil {
		return err
	}
	return c.JSON(item)
}

// update acepta solo estadoAtencion y nota: el mensaje es el registro de lo que
// realmente se mandó.
func (h whatsAppHandler) update(c fiber.Ctx) error {
	id, err := whatsAppID(c)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := jsonBody(c, &fields); err != nil {
		return err
	}
	var changes whatsapp.Cambios
	for key, raw := range fields {
		var value *string
		switch key {
		case "estadoAtencion", "nota":
			if err := json.Unmarshal(raw, &value); err != nil || value == nil {
				return badRequest(errors.New(key + " debe ser un texto"))
			}
		default:
			return badRequest(errors.New("solo puedes cambiar estadoAtencion y nota"))
		}
		if key == "nota" {
			changes.Nota = value
		} else {
			changes.EstadoAtencion = value
		}
	}
	if err := changes.Validar(); err != nil {
		return badRequest(err)
	}
	// El lector también edita, así que el actor no lo pone adminOnly.
	user := c.Locals(currentUserKey{}).(auth.User)
	ctx := audit.WithActor(c.Context(), audit.Actor{ID: user.ID, Name: user.Name})
	item, err := h.repository.Editar(ctx, id, whatsAppOwner(c), changes)
	if err != nil {
		return err
	}
	return c.JSON(item)
}

func (h whatsAppHandler) remove(c fiber.Ctx) error {
	id, err := whatsAppID(c)
	if err != nil {
		return err
	}
	if err := h.repository.Eliminar(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// test responde 202: el mensaje queda en la cola y el worker lo envía en
// segundos. El resultado se consulta con GET /:id.
func (h whatsAppHandler) test(c fiber.Ctx) error {
	user := c.Locals(currentUserKey{}).(auth.User)
	item, err := h.repository.EncolarPrueba(c.Context(), user.ID)
	if errors.Is(err, whatsapp.ErrPruebaReciente) {
		c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int(whatsapp.EsperaPrueba.Seconds())))
	}
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusAccepted).JSON(item)
}

func (h whatsAppHandler) settings(c fiber.Ctx) error {
	settings, err := h.repository.Ajustes(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(settings)
}

func (h whatsAppHandler) updateSettings(c fiber.Ctx) error {
	var fields map[string]json.RawMessage
	if err := jsonBody(c, &fields); err != nil {
		return err
	}
	var changes whatsapp.CambiosAjustes
	for key, raw := range fields {
		switch key {
		case "activo":
			if err := json.Unmarshal(raw, &changes.Activo); err != nil || changes.Activo == nil {
				return badRequest(errors.New("activo debe ser true o false"))
			}
		case "niveles":
			if err := json.Unmarshal(raw, &changes.Niveles); err != nil || changes.Niveles == nil {
				return badRequest(errors.New("niveles debe ser una lista de textos"))
			}
		case "antispamMinutos":
			if err := json.Unmarshal(raw, &changes.AntispamMinutos); err != nil || changes.AntispamMinutos == nil {
				return badRequest(errors.New("antispamMinutos debe ser un entero"))
			}
		default:
			return badRequest(errors.New("solo puedes cambiar activo, niveles y antispamMinutos"))
		}
	}
	if err := changes.Validar(); err != nil {
		return badRequest(err)
	}
	settings, err := h.repository.EditarAjustes(c.Context(), changes)
	if err != nil {
		return err
	}
	return c.JSON(settings)
}

func whatsAppID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, badRequest(errors.New("id de notificación inválido"))
	}
	return id, nil
}
