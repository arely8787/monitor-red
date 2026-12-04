package devices

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"
)

var (
	ErrNotFound    = errors.New("dispositivo no encontrado")
	ErrDuplicateIP = errors.New("la IP o hostname ya está registrada")
)

type Device struct {
	ID          int64  `json:"id"`
	Nombre      string `json:"nombre"`
	IP          string `json:"ip"`
	Tipo        string `json:"tipo"`
	Ubicacion   string `json:"ubicacion"`
	Descripcion string `json:"descripcion"`
	Estado      string `json:"estado"`
	// CPU y Memoria son los de la última muestra; null si no se midieron.
	CPU     *int     `json:"cpu"`
	Memoria *float64 `json:"memoria"`
	// Uptime sigue sin medirse: null, nunca 0.
	Uptime     *int64    `json:"uptime"`
	Metodo     string    `json:"metodo"`
	Fabricante string    `json:"fabricante"`
	Modelo     string    `json:"modelo"`
	UltimoPing string    `json:"ultimoPing"`
	RESTCONF   *RESTCONF `json:"restconf,omitempty"`
}

type Input struct {
	Nombre        string         `json:"nombre"`
	IP            string         `json:"ip"`
	Tipo          string         `json:"tipo"`
	Ubicacion     string         `json:"ubicacion"`
	Metodo        string         `json:"metodo"`
	Descripcion   string         `json:"descripcion"`
	ComunidadSNMP string         `json:"comunidadSnmp"`
	Fabricante    string         `json:"fabricante"`
	Modelo        string         `json:"modelo"`
	RESTCONF      *RESTCONFInput `json:"restconf"`
}

type Repository interface {
	List(context.Context) ([]Device, error)
	Get(context.Context, int64) (Device, error)
	Create(context.Context, Input) (Device, error)
	Update(context.Context, int64, Input) (Device, error)
	Delete(context.Context, int64) error
}

func Validate(input *Input) error {
	input.Nombre = strings.TrimSpace(input.Nombre)
	input.IP = strings.TrimSpace(input.IP)
	input.Tipo = strings.TrimSpace(input.Tipo)
	input.Ubicacion = strings.TrimSpace(input.Ubicacion)
	input.Metodo = strings.TrimSpace(input.Metodo)
	input.Descripcion = strings.TrimSpace(input.Descripcion)
	input.Fabricante = strings.TrimSpace(input.Fabricante)
	input.Modelo = strings.TrimSpace(input.Modelo)

	if input.Nombre == "" {
		return errors.New("el nombre es obligatorio")
	}
	if len(input.Nombre) > 255 {
		return errors.New("el nombre no puede superar 255 caracteres")
	}
	if !validHost(input.IP) {
		return errors.New("la IP o hostname no tiene un formato válido")
	}
	if !oneOf(input.Tipo, "router", "switch", "servidor") {
		return errors.New("el tipo debe ser router, switch o servidor")
	}
	if !oneOf(input.Metodo, "snmp", "restconf", "ping") {
		return errors.New("el método debe ser snmp, restconf o ping")
	}
	if input.RESTCONF != nil {
		if input.Metodo != "restconf" {
			return errors.New("la configuración RESTCONF requiere método restconf")
		}
		return validateRESTCONF(input.RESTCONF)
	}
	return nil
}

var hostname = regexp.MustCompile(`(?i)^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)(?:\.(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?))*$`)

func validHost(value string) bool {
	return net.ParseIP(value) != nil || (len(value) <= 253 && hostname.MatchString(value))
}

func oneOf(value string, allowed ...string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}

func Timestamp(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func InvalidID(value string) error {
	return fmt.Errorf("id de dispositivo inválido: %s", value)
}
