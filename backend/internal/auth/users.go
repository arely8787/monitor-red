package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	Admin    = "admin"
	Operator = "operador"
	Reader   = "lector"
)

var (
	ErrNotFound       = errors.New("usuario no encontrado")
	ErrDuplicateEmail = errors.New("el correo ya está registrado")
	ErrLastAdmin      = errors.New("debe quedar al menos un administrador activo")
	ErrAdminExists    = errors.New("ya existe un administrador")
	ErrWhatsAppPhone  = errors.New("registra un número de WhatsApp antes de activar los avisos")
)

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"nombre"`
	Role      string    `json:"-"` // Solo se establece en una sesión.
	Roles     []string  `json:"roles"`
	Active    bool      `json:"activo"`
	CreatedAt time.Time `json:"createdAt"`
	// Teléfono en formato E.164 (+527711234567); null si no lo ha registrado.
	Phone    *string `json:"telefonoWhatsapp"`
	WhatsApp bool    `json:"whatsappActivo"`
	Version  int64   `json:"-"`
}

type Changes struct {
	Email  *string  `json:"email"`
	Name   *string  `json:"nombre"`
	Roles  []string `json:"-"` // nil conserva los roles actuales.
	Active *bool    `json:"activo"`
	// El teléfono no se puede borrar: nil lo conserva.
	Phone    *string `json:"telefonoWhatsapp"`
	WhatsApp *bool   `json:"whatsappActivo"`
}

type Assignee struct {
	ID   int64  `json:"id"`
	Name string `json:"nombre"`
}

type Users interface {
	Assignable(context.Context) ([]Assignee, error)
	RecordLogin(context.Context, User) error
	FindLogin(context.Context, string) (User, string, error)
	Get(context.Context, int64) (User, error)
	List(context.Context, int64, int) ([]User, error)
	Create(context.Context, User, string, bool) (User, error)
	Update(context.Context, int64, Changes, *string) (User, error)
}

func Email(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 255 {
		return "", errors.New("correo inválido")
	}
	return value, nil
}

func Name(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > 255 || strings.ContainsRune(value, 0) {
		return "", errors.New("nombre inválido")
	}
	return value, nil
}

// Phone valida y normaliza un número de WhatsApp a E.164. Acepta 10 dígitos
// mexicanos (7711234567 → +527711234567) o el formato internacional con +.
// Ignora espacios, guiones, puntos y paréntesis.
func Phone(value string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '-', '.', '(', ')':
			return -1
		}
		return r
	}, strings.TrimSpace(value))
	if cleaned == "" {
		return "", errors.New("el número de WhatsApp es obligatorio")
	}
	digits, international := strings.CutPrefix(cleaned, "+")
	if digits == "" || strings.TrimFunc(digits, func(r rune) bool { return r >= '0' && r <= '9' }) != "" {
		return "", errors.New("el número de WhatsApp solo puede tener dígitos y, al inicio, el signo +")
	}
	if !international {
		if len(digits) != 10 || digits[0] == '0' {
			return "", errors.New("escribe 10 dígitos (ej. 7711234567) o el número con + y código de país")
		}
		return "+52" + digits, nil
	}
	if national, mexican := strings.CutPrefix(digits, "52"); mexican {
		// +521 + 10 dígitos es el formato anterior de celulares mexicanos.
		if len(national) == 11 && national[0] == '1' {
			national = national[1:]
		}
		if len(national) != 10 || national[0] == '0' {
			return "", errors.New("un número de México lleva +52 y 10 dígitos")
		}
		return "+52" + national, nil
	}
	if len(digits) < 8 || len(digits) > 15 || digits[0] == '0' {
		return "", errors.New("el formato internacional lleva + y de 8 a 15 dígitos, sin empezar en 0")
	}
	return "+" + digits, nil
}

func ValidRole(role string) bool { return role == Admin || role == Operator || role == Reader }

func HashPassword(password string) (string, error) {
	if utf8.RuneCountInString(password) < 12 || len(password) > 72 {
		return "", errors.New("la contraseña debe tener al menos 12 caracteres y hasta 72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func ValidateRoles(roles []string) error {
	if len(roles) == 0 {
		return errors.New("asigna al menos un rol")
	}
	seen := make(map[string]bool)
	for _, role := range roles {
		if !ValidRole(role) {
			return errors.New("rol inválido: usa admin, operador o lector")
		}
		if seen[role] {
			return errors.New("no se permiten roles repetidos")
		}
		seen[role] = true
	}
	return nil
}
