package whatsapp

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"monitor-red/backend/internal/alerts"
)

var (
	ErrNoEncontrado   = errors.New("notificación de WhatsApp no encontrada")
	ErrSinTelefono    = errors.New("registra tu número de WhatsApp en tu perfil antes de enviar una prueba")
	ErrDesactivado    = errors.New("las notificaciones por WhatsApp están desactivadas en la configuración")
	ErrPruebaReciente = errors.New("ya pediste un mensaje de prueba; espera un minuto antes de pedir otro")
)

// EsperaPrueba es el tiempo mínimo entre mensajes de prueba de una persona.
const EsperaPrueba = time.Minute

// LongitudMaximaNota coincide con el CHECK de notificaciones_whatsapp.nota.
const LongitudMaximaNota = 2000

// Registro es una fila del historial. El teléfono siempre va enmascarado.
type Registro struct {
	ID             int64      `json:"id"`
	AlertaID       *int64     `json:"alertaId"`
	DeviceID       *int64     `json:"deviceId"`
	Dispositivo    *string    `json:"dispositivo"`
	UsuarioID      *int64     `json:"usuarioId"`
	UsuarioNombre  *string    `json:"usuarioNombre"`
	Telefono       string     `json:"telefono"`
	Nivel          string     `json:"nivel"`
	Descripcion    string     `json:"descripcion"`
	EstadoEnvio    string     `json:"estadoEnvio"`
	Intentos       int        `json:"intentos"`
	UltimoError    *string    `json:"ultimoError"`
	EstadoAtencion string     `json:"estadoAtencion"`
	Nota           string     `json:"nota"`
	CreadoEn       time.Time  `json:"creadoEn"`
	EnviadoEn      *time.Time `json:"enviadoEn"`
	ActualizadoEn  time.Time  `json:"actualizadoEn"`
}

// Detalle agrega el mensaje tal cual se envió.
type Detalle struct {
	Registro
	Recomendacion string  `json:"recomendacion"`
	Mensaje       string  `json:"mensaje"`
	IDExterno     *string `json:"idExterno"`
}

// Consulta filtra el historial. Propietario limita a las filas de una persona
// (los lectores) y se suma a los filtros, no los reemplaza.
type Consulta struct {
	Propietario                        *int64
	Desde, Hasta                       *time.Time
	Nivel, EstadoEnvio, EstadoAtencion string
	DeviceID, UsuarioID, Cursor        *int64
	Limite                             int
}

// Cambios son los únicos campos editables; nil deja el valor actual.
type Cambios struct {
	EstadoAtencion *string
	Nota           *string
}

// Registros es el historial visto por la API. propietario nil es un admin; si
// no, las filas de otras personas responden ErrNoEncontrado.
type Registros interface {
	Listar(context.Context, Consulta) ([]Registro, error)
	Obtener(ctx context.Context, id int64, propietario *int64) (Detalle, error)
	Editar(ctx context.Context, id int64, propietario *int64, cambios Cambios) (Detalle, error)
	Eliminar(ctx context.Context, id int64) error
	// EncolarPrueba deja un mensaje de prueba pendiente para el número de la
	// persona; lo envía el worker, igual que los avisos.
	EncolarPrueba(ctx context.Context, usuarioID int64) (Detalle, error)
}

func NivelValido(v string) bool { return alerts.ValidLevel(v) || v == alerts.LevelStable }

func EstadoEnvioValido(v string) bool {
	return v == "pendiente" || v == "enviado" || v == "fallido"
}

func EstadoAtencionValido(v string) bool {
	return v == "sin_revisar" || v == "en_revision" || v == "atendida"
}

// Validar revisa los cambios y quita los espacios sobrantes de la nota.
func (c *Cambios) Validar() error {
	if c.EstadoAtencion == nil && c.Nota == nil {
		return errors.New("indica estadoAtencion o nota")
	}
	if c.EstadoAtencion != nil && !EstadoAtencionValido(*c.EstadoAtencion) {
		return errors.New("estadoAtencion inválido: usa sin_revisar, en_revision o atendida")
	}
	if c.Nota != nil {
		nota := strings.TrimSpace(*c.Nota)
		if !utf8.ValidString(nota) || strings.ContainsRune(nota, 0) {
			return errors.New("la nota contiene caracteres no permitidos")
		}
		if utf8.RuneCountInString(nota) > LongitudMaximaNota {
			return errors.New("la nota admite hasta 2000 caracteres")
		}
		c.Nota = &nota
	}
	return nil
}

// ArmarPrueba construye el mensaje de prueba con las mismas cinco variables de
// la plantilla que los avisos.
func ArmarPrueba(hora time.Time) Mensaje {
	const (
		descripcion   = "Este es un mensaje de prueba. Las notificaciones por WhatsApp funcionan."
		recomendacion = "No tienes que hacer nada."
	)
	cuando := FormatearHora(hora)
	return Mensaje{
		Texto: strings.Join([]string{
			"🟢 Mensaje de prueba — monitor-red",
			"Descripción: " + descripcion,
			"Hora: " + cuando,
			"Recomendación: " + recomendacion,
		}, "\n"),
		Parametros: []string{NombresNivel[alerts.LevelStable], "Mensaje de prueba", descripcion, cuando, recomendacion},
	}
}
