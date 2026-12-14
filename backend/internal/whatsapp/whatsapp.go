// Package whatsapp envía avisos de alertas por WhatsApp.
//
// El proveedor se elige con WHATSAPP_PROVEEDOR: "log" escribe el mensaje en la
// consola (desarrollo y pruebas) y "meta" usará la WhatsApp Cloud API.
package whatsapp

import (
	"context"
	"log"
	"strings"
)

// Proveedores admitidos en WHATSAPP_PROVEEDOR.
const (
	ProveedorLog  = "log"
	ProveedorMeta = "meta"
)

// Valores predeterminados de la configuración.
const (
	IdiomaPredeterminado        = "es_MX"
	RetencionDiasPredeterminada = 90
	RetencionDiasMinima         = 1
	RetencionDiasMaxima         = 365
)

// Mensaje es lo que se envía a un destinatario. Texto es el mensaje completo
// (para el proveedor log y el historial) y Parametros son las variables de la
// plantilla de Meta, en orden.
type Mensaje struct {
	Texto      string
	Parametros []string
}

// Enviador entrega un mensaje a un teléfono en formato E.164 y devuelve el ID
// que asigna el proveedor, si lo hay.
type Enviador interface {
	Enviar(ctx context.Context, telefono string, msg Mensaje) (idExterno string, err error)
}

// Config son las variables WHATSAPP_* del entorno. Token nunca se escribe en
// logs ni en errores.
type Config struct {
	Proveedor     string
	Token         string
	PhoneNumberID string
	Plantilla     string
	Idioma        string
	APIVersion    string
	RetencionDias int
}

// Faltantes lista las variables obligatorias del proveedor que están vacías.
func (c Config) Faltantes() []string {
	if c.Proveedor != ProveedorMeta {
		return nil
	}
	var faltan []string
	if c.Token == "" {
		faltan = append(faltan, "WHATSAPP_TOKEN")
	}
	if c.PhoneNumberID == "" {
		faltan = append(faltan, "WHATSAPP_PHONE_NUMBER_ID")
	}
	return faltan
}

// Nuevo elige el enviador según la configuración. Nunca falla: si el proveedor
// meta no está listo, devuelve el enviador log y un aviso para el arranque, así
// la aplicación sigue funcionando sin mandar mensajes reales.
func Nuevo(c Config) (Enviador, string) {
	if c.Proveedor != ProveedorMeta {
		return EnviadorLog{}, ""
	}
	if faltan := c.Faltantes(); len(faltan) > 0 {
		return EnviadorLog{}, "WhatsApp: el proveedor meta requiere " + strings.Join(faltan, " y ") +
			"; los mensajes se escribirán en la consola en lugar de enviarse"
	}
	// El enviador de Meta llega en la Tarea 10.
	return EnviadorLog{}, "WhatsApp: el proveedor meta todavía no está disponible; " +
		"los mensajes se escribirán en la consola en lugar de enviarse"
}

// EnviadorLog escribe el mensaje en la consola en lugar de enviarlo.
type EnviadorLog struct {
	// Logf permite capturar la salida en pruebas; nil usa log.Printf.
	Logf func(format string, args ...any)
}

func (e EnviadorLog) Enviar(ctx context.Context, telefono string, msg Mensaje) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	logf := e.Logf
	if logf == nil {
		logf = log.Printf
	}
	logf("whatsapp (log): para %s\n%s", Enmascarar(telefono), msg.Texto)
	return "", nil
}

// Enmascarar oculta la parte central de un teléfono para logs y bitácora:
// +527711234567 → +52771****567.
func Enmascarar(telefono string) string {
	if len(telefono) < 10 {
		return "****"
	}
	return telefono[:6] + "****" + telefono[len(telefono)-3:]
}
