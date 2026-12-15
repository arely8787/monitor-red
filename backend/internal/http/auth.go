package http

import (
	"encoding/json"
	"errors"
	"math"
	"mime"
	"slices"
	"strconv"
	"strings"
	"time"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/auth"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
)

type Authentication struct {
	Users        auth.Users
	Sessions     auth.Sessions
	TTL          time.Duration
	SecureCookie bool
	dummyHash    []byte
}

func NewAuthentication(users auth.Users, sessions auth.Sessions, ttl time.Duration, secureCookie bool) (*Authentication, error) {
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("unused dummy for timing"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Authentication{Users: users, Sessions: sessions, TTL: ttl, SecureCookie: secureCookie, dummyHash: dummyHash}, nil
}

const sessionCookie = "monitor_red_session"

type currentUserKey struct{}

var errAdminOnly = fiber.NewError(fiber.StatusForbidden, "Solo un administrador puede hacer esto.")

func csrf(origins []string) fiber.Handler {
	return func(c fiber.Ctx) error {
		origin := c.Get("Origin")
		if c.Get("X-CSRF-Protection") != "1" || (origin != "" && !slices.Contains(origins, origin)) {
			return fiber.NewError(fiber.StatusForbidden, "solicitud CSRF rechazada")
		}
		return c.Next()
	}
}

func jsonBody(c fiber.Ctx, dst any) error {
	typ, _, err := mime.ParseMediaType(c.Get("Content-Type"))
	if err != nil || typ != "application/json" {
		return fiber.ErrUnsupportedMediaType
	}
	if err := c.Bind().JSON(dst); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "el cuerpo JSON no es válido")
	}
	return nil
}

func (a *Authentication) cookie(c fiber.Ctx, token string, age int) {
	c.Cookie(&fiber.Cookie{
		Name: sessionCookie, Value: token, Path: "/", HTTPOnly: true,
		Secure: a.SecureCookie, SameSite: fiber.CookieSameSiteLaxMode, MaxAge: age,
	})
}

func (a *Authentication) login(c fiber.Ctx) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	ip := c.RequestCtx().RemoteIP().String()
	email, emailErr := auth.Email(input.Email)
	allowed, err := a.Sessions.AllowLogin(c.Context(), ip, email)
	if err != nil {
		return fiber.ErrServiceUnavailable
	}
	if !allowed {
		c.Set("Retry-After", "60")
		return fiber.NewError(fiber.StatusTooManyRequests, "demasiados intentos de inicio de sesión")
	}
	hash := a.dummyHash
	var user auth.User
	found := false
	if emailErr == nil {
		var stored string
		user, stored, err = a.Users.FindLogin(c.Context(), email)
		if err != nil && !errors.Is(err, auth.ErrNotFound) {
			return err
		}
		if err == nil && user.Active && len(user.Roles) > 0 && auth.ValidRole(user.Roles[0]) {
			cost, hashErr := bcrypt.Cost([]byte(stored))
			if hashErr == nil && cost >= bcrypt.MinCost && cost <= 14 {
				hash, found = []byte(stored), true
			}
		}
	}
	validLength := len(input.Password) > 0 && len(input.Password) <= 72
	password := input.Password
	if !validLength {
		password = ""
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte(password)); err != nil || !found || !validLength {
		return fiber.NewError(fiber.StatusUnauthorized, "correo o contraseña incorrectos")
	}
	if len(user.Roles) > 1 {
		token, err := a.Sessions.CreateSelection(c.Context(), auth.Selection{UserID: user.ID, Version: user.Version})
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
		return c.JSON(fiber.Map{"seleccionarRol": true, "roles": user.Roles, "tokenSeleccion": token})
	}
	user.Role = user.Roles[0]
	return a.startSession(c, user)
}

func (a *Authentication) selectRole(c fiber.Ctx) error {
	var input struct {
		Token string `json:"tokenSeleccion"`
		Role  string `json:"rol"`
	}
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	selection, err := a.Sessions.ConsumeSelection(c.Context(), input.Token)
	invalid := fiber.NewError(fiber.StatusUnauthorized, "La selección de rol venció o no es válida. Vuelve a iniciar sesión.")
	if errors.Is(err, auth.ErrNoSession) {
		return invalid
	}
	if err != nil {
		return fiber.ErrServiceUnavailable
	}
	user, err := a.Users.Get(c.Context(), selection.UserID)
	if errors.Is(err, auth.ErrNotFound) {
		return invalid
	}
	if err != nil {
		return err
	}
	if !user.Active || user.Version != selection.Version {
		return invalid
	}
	if !auth.ValidRole(input.Role) || !slices.Contains(user.Roles, input.Role) {
		return fiber.NewError(fiber.StatusForbidden, "No tienes asignado ese rol.")
	}
	user.Role = input.Role
	return a.startSession(c, user)
}

func (a *Authentication) startSession(c fiber.Ctx, user auth.User) error {
	if previous := c.Cookies(sessionCookie); previous != "" {
		if err := a.Sessions.Delete(c.Context(), previous); err != nil {
			return fiber.ErrServiceUnavailable
		}
	}
	token, err := a.Sessions.Create(c.Context(), auth.Session{UserID: user.ID, Version: user.Version, Role: user.Role}, a.TTL)
	if err != nil {
		return fiber.ErrServiceUnavailable
	}
	if err := a.Users.RecordLogin(c.Context(), user); err != nil {
		_ = a.Sessions.Delete(c.Context(), token)
		return err
	}
	a.cookie(c, token, int(math.Ceil(a.TTL.Seconds())))
	return sessionProfile(c, user)
}

func (a *Authentication) require(c fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	token := c.Cookies(sessionCookie)
	if token == "" {
		return fiber.ErrUnauthorized
	}
	session, err := a.Sessions.Get(c.Context(), token)
	if errors.Is(err, auth.ErrNoSession) {
		return fiber.ErrUnauthorized
	}
	if err != nil {
		return fiber.ErrServiceUnavailable
	}
	user, err := a.Users.Get(c.Context(), session.UserID)
	if errors.Is(err, auth.ErrNotFound) {
		return fiber.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	if !user.Active || user.Version != session.Version || !auth.Can(session.Role, auth.AccessAccount) || !slices.Contains(user.Roles, session.Role) {
		return fiber.ErrUnauthorized
	}
	user.Role = session.Role
	c.Locals(currentUserKey{}, user)
	c.SetContext(audit.WithActor(c.Context(), audit.Actor{ID: user.ID, Name: user.Name}))
	return c.Next()
}

var adminOnly = requirePermission(auth.Administer)

func requirePermission(permission auth.Permission) fiber.Handler {
	return func(c fiber.Ctx) error {
		user := c.Locals(currentUserKey{}).(auth.User)
		if !auth.Can(user.Role, permission) {
			if permission == auth.Administer {
				return errAdminOnly
			}
			return fiber.NewError(fiber.StatusForbidden, "Tu rol activo no permite esta acción.")
		}
		return c.Next()
	}
}

func (a *Authentication) assignable(c fiber.Ctx) error {
	items, err := a.Users.Assignable(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"items": items})
}

func (a *Authentication) logout(c fiber.Ctx) error {
	if err := a.Sessions.Delete(c.Context(), c.Cookies(sessionCookie)); err != nil {
		return fiber.ErrServiceUnavailable
	}
	a.cookie(c, "", -1)
	return c.SendStatus(fiber.StatusNoContent)
}

func sessionProfile(c fiber.Ctx, user auth.User) error {
	return c.JSON(struct {
		auth.User
		Role string `json:"rol"`
	}{user, user.Role})
}

func me(c fiber.Ctx) error { return sessionProfile(c, c.Locals(currentUserKey{}).(auth.User)) }

// Distingue un campo omitido en PATCH de una lista nula o vacía.
type roleInput struct {
	Legacy json.RawMessage `json:"rol"`
	Roles  json.RawMessage `json:"roles"`
}

func (input roleInput) parse(required bool) ([]string, error) {
	if input.Legacy != nil {
		return nil, fiber.NewError(400, "usa roles en lugar de rol")
	}
	if !required && input.Roles == nil {
		return nil, nil
	}
	var roles []string
	if err := json.Unmarshal(input.Roles, &roles); err != nil {
		return nil, fiber.NewError(400, "roles debe ser una lista de textos")
	}
	if err := auth.ValidateRoles(roles); err != nil {
		return nil, badRequest(err)
	}
	return roles, nil
}

func userPatch(c fiber.Ctx) (auth.Changes, error) {
	var input struct {
		auth.Changes
		roleInput
	}
	if err := jsonBody(c, &input); err != nil {
		return auth.Changes{}, err
	}
	patch := input.Changes
	roles, err := input.roleInput.parse(false)
	if err != nil {
		return patch, err
	}
	patch.Roles = roles
	if patch.Email == nil && patch.Name == nil && patch.Roles == nil && patch.Active == nil &&
		patch.Phone == nil && patch.WhatsApp == nil {
		return patch, fiber.NewError(fiber.StatusBadRequest, "indica al menos un campo editable")
	}
	if patch.Email != nil {
		email, err := auth.Email(*patch.Email)
		if err != nil {
			return patch, badRequest(err)
		}
		patch.Email = &email
	}
	if patch.Name != nil {
		name, err := auth.Name(*patch.Name)
		if err != nil {
			return patch, badRequest(err)
		}
		patch.Name = &name
	}
	if patch.Phone != nil {
		phone, err := auth.Phone(*patch.Phone)
		if err != nil {
			return patch, badRequest(err)
		}
		patch.Phone = &phone
	}
	return patch, nil
}

// updateMe deja que cada usuario cambie solo su número de
// WhatsApp y si quiere recibir avisos. Cualquier otro campo se rechaza.
func (a *Authentication) updateMe(c fiber.Ctx) error {
	user := c.Locals(currentUserKey{}).(auth.User)
	var fields map[string]json.RawMessage
	if err := jsonBody(c, &fields); err != nil {
		return err
	}
	if len(fields) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "indica telefonoWhatsapp o whatsappActivo")
	}
	var patch auth.Changes
	for key, raw := range fields {
		switch key {
		case "telefonoWhatsapp":
			var value *string
			if err := json.Unmarshal(raw, &value); err != nil || value == nil {
				return fiber.NewError(fiber.StatusBadRequest, "telefonoWhatsapp debe ser un texto")
			}
			phone, err := auth.Phone(*value)
			if err != nil {
				return badRequest(err)
			}
			patch.Phone = &phone
		case "whatsappActivo":
			var value *bool
			if err := json.Unmarshal(raw, &value); err != nil || value == nil {
				return fiber.NewError(fiber.StatusBadRequest, "whatsappActivo debe ser true o false")
			}
			patch.WhatsApp = value
		default:
			return fiber.NewError(fiber.StatusBadRequest, "desde tu perfil solo puedes cambiar telefonoWhatsapp y whatsappActivo")
		}
	}
	updated, err := a.Users.Update(c.Context(), user.ID, patch, nil)
	if err != nil {
		return err
	}
	updated.Role = user.Role
	return sessionProfile(c, updated)
}

func (a *Authentication) updateUser(c fiber.Ctx) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	patch, err := userPatch(c)
	if err != nil {
		return err
	}
	user, err := a.Users.Update(c.Context(), id, patch, nil)
	if err != nil {
		return err
	}
	return c.JSON(user)
}

func (a *Authentication) changePassword(c fiber.Ctx) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	var input struct {
		Password string `json:"password"`
	}
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return badRequest(err)
	}
	if _, err := a.Users.Update(c.Context(), id, auth.Changes{}, &hash); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (a *Authentication) createUser(c fiber.Ctx) error {
	var input struct {
		Email string `json:"email"`
		Name  string `json:"nombre"`
		roleInput
		Password string `json:"password"`
		Phone    string `json:"telefonoWhatsapp"`
		WhatsApp *bool  `json:"whatsappActivo"`
	}
	if err := jsonBody(c, &input); err != nil {
		return err
	}
	email, err := auth.Email(input.Email)
	if err != nil {
		return badRequest(err)
	}
	name, err := auth.Name(input.Name)
	if err != nil {
		return badRequest(err)
	}
	roles, err := input.roleInput.parse(true)
	if err != nil {
		return err
	}
	// No hay registro público: el alta del admin es la única que pide el número.
	phone, err := auth.Phone(input.Phone)
	if err != nil {
		return badRequest(err)
	}
	// Por defecto quien recibe un número también recibe avisos; puede apagarlos en su perfil.
	whatsapp := input.WhatsApp == nil || *input.WhatsApp
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return badRequest(err)
	}
	user, err := a.Users.Create(c.Context(), auth.User{Email: email, Name: name, Roles: roles, Phone: &phone, WhatsApp: whatsapp}, hash, false)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(user)
}

func (a *Authentication) getUser(c fiber.Ctx) error {
	id, err := userID(c)
	if err != nil {
		return err
	}
	user, err := a.Users.Get(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(user)
}

func userID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "id de usuario inválido")
	}
	return id, nil
}

func (a *Authentication) listUsers(c fiber.Ctx) error {
	cursor, err := strconv.ParseInt(strings.TrimSpace(c.Query("cursor", "0")), 10, 64)
	if err != nil || cursor < 0 {
		return fiber.NewError(fiber.StatusBadRequest, "cursor inválido")
	}
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		return fiber.NewError(fiber.StatusBadRequest, "limit debe estar entre 1 y 100")
	}
	list, err := a.Users.List(c.Context(), cursor, limit+1)
	if err != nil {
		return err
	}
	var next *int64
	if len(list) > limit {
		list = list[:limit]
		next = &list[limit-1].ID
	}
	return c.JSON(fiber.Map{"items": list, "nextCursor": next})
}
