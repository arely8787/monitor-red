package whatsapp

import (
	"context"
	"errors"
	"slices"

	"monitor-red/backend/internal/alerts"
)

// Niveles que pueden generar mensaje, en el orden en que se muestran.
var Niveles = []string{alerts.LevelLow, alerts.LevelMedium, alerts.LevelCritical, alerts.LevelStable}

// AntispamMaximoMinutos coincide con el CHECK de whatsapp_ajustes.
const AntispamMaximoMinutos = 1440

// Ajustes de WhatsApp guardados en PostgreSQL.
type Ajustes struct {
	// Activo es el switch global.
	Activo bool `json:"activo"`
	// Niveles que generan mensaje. El estable depende además de que se haya
	// avisado la apertura de esa alerta.
	Niveles         []string `json:"niveles"`
	AntispamMinutos int      `json:"antispamMinutos"`
}

// Avisa indica si el nivel genera mensaje.
func (a Ajustes) Avisa(nivel string) bool { return a.Activo && slices.Contains(a.Niveles, nivel) }

// CambiosAjustes son los campos a cambiar; nil deja el valor guardado.
type CambiosAjustes struct {
	Activo          *bool
	Niveles         *[]string
	AntispamMinutos *int
}

// EditorAjustes lee y cambia los ajustes desde la API. Siempre van a
// PostgreSQL, sin copia en memoria, para que app1 y app2 vean el mismo valor.
type EditorAjustes interface {
	Ajustes(context.Context) (Ajustes, error)
	EditarAjustes(context.Context, CambiosAjustes) (Ajustes, error)
}

// Validar revisa los cambios y deja los niveles sin repetidos y en orden.
func (c *CambiosAjustes) Validar() error {
	if c.Activo == nil && c.Niveles == nil && c.AntispamMinutos == nil {
		return errors.New("envía al menos un ajuste de WhatsApp")
	}
	if m := c.AntispamMinutos; m != nil && (*m < 0 || *m > AntispamMaximoMinutos) {
		return errors.New("antispamMinutos debe estar entre 0 y 1440")
	}
	if c.Niveles == nil {
		return nil
	}
	for _, nivel := range *c.Niveles {
		if !slices.Contains(Niveles, nivel) {
			return errors.New("niveles solo admite bajo, medio, critico y estable")
		}
	}
	ordenados := make([]string, 0, len(Niveles))
	for _, nivel := range Niveles {
		if slices.Contains(*c.Niveles, nivel) {
			ordenados = append(ordenados, nivel)
		}
	}
	if len(ordenados) == 0 || ordenados[0] == alerts.LevelStable {
		return errors.New("elige al menos un nivel de alerta (bajo, medio o critico); para no enviar nada, apaga las notificaciones")
	}
	c.Niveles = &ordenados
	return nil
}
