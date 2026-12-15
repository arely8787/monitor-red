package monitoring

import "fmt"

// AlertThresholds son los umbrales de las alertas de CPU y memoria (un solo
// juego para ambas). Viven en monitor_settings y el worker los lee de
// PostgreSQL en cada muestra, así las dos réplicas usan siempre el mismo valor.
type AlertThresholds struct {
	// HighPercent abre la alerta de nivel bajo (alta sostenida).
	HighPercent int
	// VeryHighPercent abre la alerta de nivel medio (muy alta).
	VeryHighPercent int
	// SamplesToOpen son las muestras seguidas sobre el umbral para abrir.
	SamplesToOpen int
	// ResolveMarginPercent es la histéresis: la alerta se resuelve cuando el
	// valor queda por debajo de umbral − margen.
	ResolveMarginPercent int
	// SamplesToResolve son las muestras seguidas por debajo de umbral − margen
	// para resolver.
	SamplesToResolve int
}

// DefaultAlertThresholds coincide con los DEFAULT de la migración 00018.
var DefaultAlertThresholds = AlertThresholds{
	HighPercent:          80,
	VeryHighPercent:      95,
	SamplesToOpen:        3,
	ResolveMarginPercent: 5,
	SamplesToResolve:     2,
}

// AlertThresholdsPatch trae solo los umbrales que se quieren cambiar.
type AlertThresholdsPatch struct {
	HighPercent          *int
	VeryHighPercent      *int
	SamplesToOpen        *int
	ResolveMarginPercent *int
	SamplesToResolve     *int
}

// Empty indica que el patch no cambia ningún umbral.
func (p AlertThresholdsPatch) Empty() bool {
	return p == AlertThresholdsPatch{}
}

// Apply devuelve los umbrales con los cambios del patch.
func (p AlertThresholdsPatch) Apply(t AlertThresholds) AlertThresholds {
	for _, field := range []struct {
		value  *int
		target *int
	}{
		{p.HighPercent, &t.HighPercent},
		{p.VeryHighPercent, &t.VeryHighPercent},
		{p.SamplesToOpen, &t.SamplesToOpen},
		{p.ResolveMarginPercent, &t.ResolveMarginPercent},
		{p.SamplesToResolve, &t.SamplesToResolve},
	} {
		if field.value != nil {
			*field.target = *field.value
		}
	}
	return t
}

// ValidationError es un ajuste inválido que el cliente puede corregir (400).
type ValidationError struct{ Message string }

func (e ValidationError) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return ValidationError{Message: fmt.Sprintf(format, args...)}
}

// Validate revisa cada umbral y la relación entre ellos. Son las mismas reglas
// que el CHECK monitor_settings_umbrales_check de la migración 00018.
func (t AlertThresholds) Validate() error {
	switch {
	case t.HighPercent < 1 || t.HighPercent > 99:
		return invalid("el umbral alto debe estar entre 1 y 99 %%")
	case t.VeryHighPercent < 2 || t.VeryHighPercent > 100:
		return invalid("el umbral muy alto debe estar entre 2 y 100 %%")
	case t.HighPercent >= t.VeryHighPercent:
		return invalid("el umbral alto (%d %%) debe ser menor que el umbral muy alto (%d %%)", t.HighPercent, t.VeryHighPercent)
	case t.SamplesToOpen < 1 || t.SamplesToOpen > 100:
		return invalid("las muestras para abrir una alerta deben estar entre 1 y 100")
	case t.ResolveMarginPercent < 1 || t.ResolveMarginPercent > 99:
		return invalid("el margen de resolución debe estar entre 1 y 99 puntos")
	case t.ResolveMarginPercent >= t.HighPercent:
		return invalid("el margen de resolución (%d) debe ser menor que el umbral alto (%d %%)", t.ResolveMarginPercent, t.HighPercent)
	case t.SamplesToResolve < 1 || t.SamplesToResolve > 100:
		return invalid("las muestras para resolver una alerta deben estar entre 1 y 100")
	}
	return nil
}
