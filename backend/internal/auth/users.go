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
	Admin  = "admin"
	Reader = "lector"
)

var (
	ErrNotFound       = errors.New("usuario no encontrado")
	ErrDuplicateEmail = errors.New("el correo ya está registrado")
	ErrLastAdmin      = errors.New("debe quedar al menos un administrador activo")
	ErrAdminExists    = errors.New("ya existe un administrador")
)

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"nombre"`
	Role      string    `json:"rol"`
	Active    bool      `json:"activo"`
	CreatedAt time.Time `json:"createdAt"`
	Version   int64     `json:"-"`
}

type Changes struct {
	Email  *string `json:"email"`
	Name   *string `json:"nombre"`
	Role   *string `json:"rol"`
	Active *bool   `json:"activo"`
}

type Users interface {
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

func ValidRole(role string) bool { return role == Admin || role == Reader }

func HashPassword(password string) (string, error) {
	if utf8.RuneCountInString(password) < 12 || len(password) > 72 {
		return "", errors.New("la contraseña debe tener al menos 12 caracteres y hasta 72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}
