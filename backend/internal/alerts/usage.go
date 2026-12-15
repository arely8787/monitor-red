package alerts

// Alertas de uso de CPU y memoria (Tarea 5b). Alta y muy alta son alertas
// separadas: con CPU al 96 % quedan abiertas las dos.
const (
	CPUHigh        = "cpu_alta"
	CPUVeryHigh    = "cpu_muy_alta"
	MemoryHigh     = "memoria_alta"
	MemoryVeryHigh = "memoria_muy_alta"
)

// Métricas que vigilan las alertas de uso.
const (
	MetricCPU    = "cpu"
	MetricMemory = "memoria"
)

// UsageRule describe una alerta de uso y el umbral que la abre.
type UsageRule struct {
	Type      string
	Metric    string // MetricCPU o MetricMemory
	Level     string
	Threshold int // porcentaje
}

// Ticket indica si la alerta abre un ticket automático: solo nivel medio
// y crítico.
func (r UsageRule) Ticket() bool { return r.Level == LevelMedium || r.Level == LevelCritical }

// UsageRules devuelve las cuatro reglas con los umbrales vigentes.
func UsageRules(high, veryHigh int) []UsageRule {
	return []UsageRule{
		{CPUHigh, MetricCPU, LevelLow, high},
		{CPUVeryHigh, MetricCPU, LevelMedium, veryHigh},
		{MemoryHigh, MetricMemory, LevelLow, high},
		{MemoryVeryHigh, MetricMemory, LevelMedium, veryHigh},
	}
}

// UsageTypes son los tipos de alerta de uso, para consultas.
func UsageTypes() []string { return []string{CPUHigh, CPUVeryHigh, MemoryHigh, MemoryVeryHigh} }

// UsageHysteresis son las muestras y el margen que deciden abrir y resolver.
type UsageHysteresis struct {
	SamplesToOpen    int
	ResolveMargin    int // puntos por debajo del umbral
	SamplesToResolve int
}

// ShouldOpen: las últimas SamplesToOpen mediciones (de la más reciente a la
// más vieja, sin huecos) están en el umbral o por encima.
func ShouldOpen(recent []float64, threshold int, h UsageHysteresis) bool {
	return h.SamplesToOpen > 0 && len(recent) >= h.SamplesToOpen &&
		all(recent[:h.SamplesToOpen], func(v float64) bool { return v >= float64(threshold) })
}

// ShouldResolve: las últimas SamplesToResolve mediciones están por debajo de
// umbral − margen. Entre ese valor y el umbral la alerta sigue abierta, así no
// se abre y cierra seguido cuando el uso ronda el umbral.
func ShouldResolve(recent []float64, threshold int, h UsageHysteresis) bool {
	limit := float64(threshold - h.ResolveMargin)
	return h.SamplesToResolve > 0 && len(recent) >= h.SamplesToResolve &&
		all(recent[:h.SamplesToResolve], func(v float64) bool { return v < limit })
}

func all(values []float64, ok func(float64) bool) bool {
	for _, v := range values {
		if !ok(v) {
			return false
		}
	}
	return true
}
