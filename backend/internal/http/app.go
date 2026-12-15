package http

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"monitor-red/backend/internal/alerts"
	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/dashboard"
	"monitor-red/backend/internal/devices"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/notifications"
	"monitor-red/backend/internal/reports"
	"monitor-red/backend/internal/tickets"
	"monitor-red/backend/internal/topology"
	"monitor-red/backend/internal/whatsapp"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
)

type errorResponse struct {
	Message string `json:"message"`
}

type Handler struct {
	repository devices.Repository
}

func New(repository devices.Repository, allowedOrigins string, ping func(context.Context) error, authentication *Authentication, connectivity *Connectivity, availabilityReader monitoring.AvailabilityReader, alertRepository alerts.Repository, ticketRepository tickets.Repository, dashboardRepository dashboard.Repository, topologyRepository topology.Repository, notificationRepository notifications.Repository, reportRepository reports.Repository, auditRepository audit.Repository, settings monitorSettingsRepository, whatsAppRepository whatsAppRepository) *fiber.App {
	origins := splitValues(allowedOrigins)
	app := newApp(origins, ping)
	protectWrite := csrf(origins)
	noStore := func(c fiber.Ctx) error {
		c.Set("Cache-Control", "no-store")
		return c.Next()
	}
	app.Post("/api/auth/login", noStore, protectWrite, authentication.login)
	app.Post("/api/auth/login/rol", noStore, protectWrite, authentication.selectRole)
	app.Get("/api/auth/me", authentication.require, me)
	app.Patch("/api/auth/me", authentication.require, protectWrite, authentication.updateMe)
	app.Post("/api/auth/logout", authentication.require, protectWrite, authentication.logout)

	users := app.Group("/api/usuarios", authentication.require)
	users.Get("/asignables", requirePermission(auth.ManageTickets), authentication.assignable)
	users.Get("/", adminOnly, authentication.listUsers)
	users.Get("/:id", adminOnly, authentication.getUser)
	users.Post("/", adminOnly, protectWrite, authentication.createUser)
	users.Patch("/:id", adminOnly, protectWrite, authentication.updateUser)
	users.Put("/:id/password", adminOnly, protectWrite, authentication.changePassword)

	app.Get("/api/dashboard", authentication.require, dashboardHandler{repository: dashboardRepository}.summary)
	app.Get("/api/reportes", authentication.require, reportHandler{repository: reportRepository}.get)

	app.Get("/api/auditoria", authentication.require, adminOnly, auditHandler{repository: auditRepository}.list)

	configuration := monitorSettingsHandler{repository: settings}
	app.Get("/api/configuracion", authentication.require, adminOnly, protectWrite, configuration.get)
	app.Patch("/api/configuracion", authentication.require, adminOnly, protectWrite, configuration.patch)

	topologyAPI := topologyHandler{repository: topologyRepository, settings: settings}
	app.Get("/api/topologia", authentication.require, topologyAPI.get)
	app.Post("/api/enlaces", authentication.require, adminOnly, protectWrite, topologyAPI.create)
	app.Delete("/api/enlaces/:id", authentication.require, adminOnly, protectWrite, topologyAPI.remove)

	registerNotifications(app, authentication.require, protectWrite, notificationRepository)
	registerWhatsApp(app, authentication.require, protectWrite, whatsAppRepository)

	h := Handler{repository: repository}
	devicesGroup := app.Group("/api/dispositivos", authentication.require)
	devicesGroup.Get("/", h.list)
	devicesGroup.Get("/:id", h.get)
	availability := availabilityHandler{reader: availabilityReader}
	devicesGroup.Get("/:id/estado", availability.current)
	devicesGroup.Get("/:id/metricas/ultima", availability.latest)
	devicesGroup.Get("/:id/metricas", availability.history)
	devicesGroup.Post("/", adminOnly, protectWrite, h.create)
	devicesGroup.Put("/:id", adminOnly, protectWrite, h.update)
	devicesGroup.Delete("/:id", adminOnly, protectWrite, h.delete)
	devicesGroup.Post("/:id/conectividad", requirePermission(auth.TestConnectivity), protectWrite, connectivity.test)

	alertsGroup := app.Group("/api/alertas", authentication.require)
	alertsAPI := alertHandler{repository: alertRepository}
	alertsGroup.Get("/", alertsAPI.list)
	alertsGroup.Get("/activas", alertsAPI.active)
	alertsGroup.Get("/:id", alertsAPI.get)
	alertsGroup.Patch("/:id", requirePermission(auth.ResolveAlerts), protectWrite, alertsAPI.resolve)

	ticketsGroup := app.Group("/api/tickets", authentication.require)
	ticketsAPI := ticketHandler{repository: ticketRepository}
	ticketsGroup.Get("/", ticketsAPI.list)
	ticketsGroup.Get("/:id", ticketsAPI.get)
	ticketsGroup.Post("/", requirePermission(auth.ManageTickets), protectWrite, ticketsAPI.create)
	ticketsGroup.Patch("/:id", requirePermission(auth.ManageTickets), protectWrite, ticketsAPI.update)
	ticketsGroup.Get("/:id/comentarios", ticketsAPI.listComments)
	ticketsGroup.Post("/:id/comentarios", requirePermission(auth.ManageTickets), protectWrite, ticketsAPI.addComment)
	return app
}

func newApp(origins []string, ping func(context.Context) error) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: errorHandler})
	app.Use(recoverer.New(recoverer.Config{PanicHandler: func(_ fiber.Ctx, _ any) error {
		return fiber.ErrInternalServerError
	}}))
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowCredentials: true,
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "X-CSRF-Protection"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
	}))

	app.Get("/healthz", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	app.Get("/readyz", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unavailable"})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})
	return app
}

func splitValues(value string) []string {
	values := strings.Split(value, ",")
	result := make([]string, 0, len(values))
	for _, item := range values {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func (h Handler) list(c fiber.Ctx) error {
	items, err := h.repository.List(c.Context())
	if err != nil {
		return err
	}
	for i := range items {
		hideRESTCONFUsername(c, &items[i])
	}
	return c.JSON(items)
}

func (h Handler) get(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(err)
	}
	item, err := h.repository.Get(c.Context(), id)
	if err != nil {
		return err
	}
	hideRESTCONFUsername(c, &item)
	return c.JSON(item)
}

func (h Handler) create(c fiber.Ctx) error {
	input, err := bindInput(c)
	if err != nil {
		return badRequest(err)
	}
	item, err := h.repository.Create(c.Context(), input)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h Handler) update(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(err)
	}
	input, err := bindInput(c)
	if err != nil {
		return badRequest(err)
	}
	item, err := h.repository.Update(c.Context(), id, input)
	if err != nil {
		return err
	}
	return c.JSON(item)
}

func (h Handler) delete(c fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return badRequest(err)
	}
	if err := h.repository.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func bindInput(c fiber.Ctx) (devices.Input, error) {
	var input devices.Input
	if err := c.Bind().Body(&input); err != nil {
		return input, errors.New("el cuerpo JSON no es válido")
	}
	// TODO: ComunidadSNMP se acepta para no romper el formulario, pero no se persiste
	// hasta que exista una estrategia de cifrado y gestión de secretos.
	if err := devices.Validate(&input); err != nil {
		return input, err
	}
	return input, nil
}

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, devices.InvalidID(value)
	}
	return id, nil
}

func badRequest(err error) error { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }

func errorHandler(c fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	message := "error interno del servidor"
	switch {
	case errors.Is(err, tickets.ErrNotFound):
		status, message = fiber.StatusNotFound, err.Error()
	case errors.Is(err, tickets.ErrAssigneeNotFound):
		status, message = fiber.StatusBadRequest, err.Error()
	case errors.Is(err, topology.ErrNotFound):
		status, message = fiber.StatusNotFound, err.Error()
	case errors.Is(err, topology.ErrInterfaceInUse):
		status, message = fiber.StatusConflict, err.Error()
	case errors.Is(err, topology.ErrDeviceNotFound):
		status, message = fiber.StatusBadRequest, err.Error()
	case errors.Is(err, notifications.ErrNotFound):
		status, message = fiber.StatusNotFound, err.Error()
	case errors.Is(err, whatsapp.ErrNoEncontrado):
		status, message = fiber.StatusNotFound, err.Error()
	case errors.Is(err, whatsapp.ErrSinTelefono):
		status, message = fiber.StatusBadRequest, err.Error()
	case errors.Is(err, whatsapp.ErrDesactivado):
		status, message = fiber.StatusConflict, err.Error()
	case errors.Is(err, whatsapp.ErrPruebaReciente):
		status, message = fiber.StatusTooManyRequests, err.Error()
	case errors.Is(err, alerts.ErrNotFound):
		status, message = fiber.StatusNotFound, err.Error()
	case errors.Is(err, auth.ErrNotFound):
		status, message = fiber.StatusNotFound, err.Error()
	case errors.Is(err, auth.ErrWhatsAppPhone):
		status, message = fiber.StatusBadRequest, err.Error()
	case errors.Is(err, auth.ErrDuplicateEmail), errors.Is(err, auth.ErrLastAdmin):
		status, message = fiber.StatusConflict, err.Error()
	case errors.Is(err, devices.ErrCredentialKey):
		status, message = fiber.StatusServiceUnavailable, err.Error()
	case errors.Is(err, devices.ErrRESTCONFUser):
		status, message = fiber.StatusBadRequest, err.Error()
	case errors.Is(err, devices.ErrNotFound):
		status, message = fiber.StatusNotFound, "no se encontró el dispositivo solicitado"
	case errors.Is(err, devices.ErrDuplicateIP):
		status, message = fiber.StatusConflict, "la IP o hostname ya está registrada"
	default:
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			status, message = fiberErr.Code, spanishMessage(fiberErr)
		}
	}
	return c.Status(status).JSON(errorResponse{Message: message})
}

// Mensajes para los errores genéricos de Fiber, que traen el texto HTTP en inglés
// (por ejemplo "Unauthorized" o "Not Found").
var statusMessages = map[int]string{
	fiber.StatusBadRequest:                  "la solicitud no es válida",
	fiber.StatusUnauthorized:                "inicia sesión para continuar",
	fiber.StatusForbidden:                   "no tienes permiso para hacer esto",
	fiber.StatusNotFound:                    "recurso no encontrado",
	fiber.StatusMethodNotAllowed:            "método no permitido",
	fiber.StatusRequestTimeout:              "la solicitud tardó demasiado",
	fiber.StatusRequestEntityTooLarge:       "el cuerpo de la solicitud es demasiado grande",
	fiber.StatusUnsupportedMediaType:        "el cuerpo debe enviarse como application/json",
	fiber.StatusTooManyRequests:             "demasiadas solicitudes",
	fiber.StatusRequestHeaderFieldsTooLarge: "las cabeceras de la solicitud son demasiado grandes",
	fiber.StatusInternalServerError:         "error interno del servidor",
	fiber.StatusNotImplemented:              "método no implementado",
	fiber.StatusBadGateway:                  "error de comunicación con otro servicio",
	fiber.StatusServiceUnavailable:          "servicio no disponible temporalmente",
}

// spanishMessage conserva los mensajes propios y traduce los textos por defecto de Fiber.
func spanishMessage(err *fiber.Error) string {
	if err.Message != "" && err.Message != fiber.NewError(err.Code).Message {
		return err.Message
	}
	if message, ok := statusMessages[err.Code]; ok {
		return message
	}
	if err.Code >= 500 {
		return statusMessages[fiber.StatusInternalServerError]
	}
	return statusMessages[fiber.StatusBadRequest]
}
