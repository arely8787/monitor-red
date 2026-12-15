package whatsapp

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // la imagen del contenedor no trae la base de zonas horarias
	"unicode/utf8"

	"monitor-red/backend/internal/alerts"
)

// ZonaHoraria de la fecha y hora de los mensajes.
const ZonaHoraria = "America/Mexico_City"

const formatoHora = "02/01/2006 15:04"

var zona = func() *time.Location {
	loc, err := time.LoadLocation(ZonaHoraria)
	if err != nil {
		panic(err) // no ocurre: time/tzdata está incluido
	}
	return loc
}()

// Aviso son los datos de una alerta para armar su mensaje.
type Aviso struct {
	// Nivel: bajo, medio o critico al abrirse; estable al resolverse.
	Nivel       string
	Tipo        string
	Dispositivo string
	IP          string // opcional
	Interfaz    string // opcional, en interfaz_caida
	// Descripcion opcional; vacía usa la del tipo de alerta.
	Descripcion string
	// Hora del evento: inicio de la alerta, o su resolución si es estable.
	Hora time.Time
}

var encabezados = map[string]string{
	alerts.LevelCritical: "🔴 Alerta CRÍTICA",
	alerts.LevelMedium:   "🟠 Alerta de nivel MEDIO",
	alerts.LevelLow:      "🟡 Alerta de nivel BAJO",
	alerts.LevelStable:   "🟢 ESTABLE: alerta resuelta",
}

// NombresNivel son los niveles en palabras, para la plantilla de Meta.
var NombresNivel = map[string]string{
	alerts.LevelCritical: "🔴 Crítico",
	alerts.LevelMedium:   "🟠 Medio",
	alerts.LevelLow:      "🟡 Bajo",
	alerts.LevelStable:   "🟢 Estable",
}

// descripcion devuelve la descripción del aviso o la del tipo de alerta.
func (a Aviso) descripcion() string {
	if d := strings.TrimSpace(a.Descripcion); d != "" {
		return d
	}
	estable := a.Nivel == alerts.LevelStable
	interfaz := a.Interfaz
	if interfaz == "" {
		interfaz = "del equipo"
	}
	switch a.Tipo {
	case alerts.AvailabilityOutage:
		if estable {
			return "El dispositivo volvió a responder."
		}
		return "El dispositivo no responde."
	case alerts.CPUHigh, alerts.CPUVeryHigh:
		if estable {
			return "El uso de CPU volvió a la normalidad."
		}
		if a.Tipo == alerts.CPUVeryHigh {
			return "El uso de CPU superó el umbral muy alto varias muestras seguidas."
		}
		return "El uso de CPU superó el umbral alto varias muestras seguidas."
	case alerts.MemoryHigh, alerts.MemoryVeryHigh:
		if estable {
			return "El uso de memoria volvió a la normalidad."
		}
		if a.Tipo == alerts.MemoryVeryHigh {
			return "El uso de memoria superó el umbral muy alto varias muestras seguidas."
		}
		return "El uso de memoria superó el umbral alto varias muestras seguidas."
	case alerts.InterfaceDown:
		if estable {
			return "La interfaz " + interfaz + " volvió a funcionar."
		}
		return "La interfaz " + interfaz + " dejó de funcionar."
	}
	if estable {
		return "La alerta se resolvió."
	}
	return "Se abrió una alerta."
}

func (a Aviso) dispositivo() string {
	nombre := strings.TrimSpace(a.Dispositivo)
	if nombre == "" {
		nombre = "Dispositivo sin nombre"
	}
	if ip := strings.TrimSpace(a.IP); ip != "" {
		return nombre + " (" + ip + ")"
	}
	return nombre
}

// FormatearHora da la hora en America/Mexico_City: 13/12/2026 22:15.
func FormatearHora(t time.Time) string { return t.In(zona).Format(formatoHora) }

// ArmarMensaje construye el texto completo (proveedor log e historial) y los
// parámetros de la plantilla de Meta, en este orden: nivel, dispositivo,
// descripción, hora y recomendación.
func ArmarMensaje(a Aviso) (Mensaje, error) {
	encabezado, ok := encabezados[a.Nivel]
	if !ok {
		return Mensaje{}, fmt.Errorf("nivel de aviso desconocido: %q", a.Nivel)
	}
	if a.Hora.IsZero() {
		return Mensaje{}, fmt.Errorf("el aviso no tiene hora")
	}
	dispositivo, descripcion := a.dispositivo(), a.descripcion()
	hora, recomendacion := FormatearHora(a.Hora), alerts.Recommendation(a.Tipo, a.Nivel)
	texto := strings.Join([]string{
		encabezado + " — monitor-red",
		"Dispositivo: " + dispositivo,
		"Descripción: " + descripcion,
		"Hora: " + hora,
		"Recomendación: " + recomendacion,
	}, "\n")
	parametros := []string{NombresNivel[a.Nivel], dispositivo, descripcion, hora, recomendacion}
	for i, p := range parametros {
		parametros[i] = parametroPlantilla(p)
	}
	return Mensaje{Texto: texto, Parametros: parametros}, nil
}

// LongitudMaximaParametro limita cada variable de la plantilla. Meta rechaza
// variables con saltos de línea, tabuladores o más de cuatro espacios
// seguidos, y limita el cuerpo completo a 1024 caracteres.
const LongitudMaximaParametro = 200

func parametroPlantilla(valor string) string {
	valor = strings.Join(strings.Fields(valor), " ")
	if utf8.RuneCountInString(valor) > LongitudMaximaParametro {
		runas := []rune(valor)
		valor = strings.TrimSpace(string(runas[:LongitudMaximaParametro-1])) + "…"
	}
	return valor
}
