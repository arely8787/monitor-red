package alerts

// LevelStable es el nivel del aviso de recuperación: no se guarda en
// alerts.severidad, se usa cuando una alerta pasa a resuelta.
const LevelStable = "estable"

// Catálogo de recomendaciones por tipo de alerta y nivel (Tarea 6).
//
// Es un mapa en Go y no una tabla: los textos quedan versionados y revisados
// en el repositorio, no requieren migración, y una prueba garantiza que cada
// combinación tiene texto. Si en la Tarea 14 se decide editarlos desde la app,
// se agrega una tabla de cambios que, cuando no tenga un texto, use este mapa.

type recommendationKey struct{ alertType, level string }

var recommendations = map[recommendationKey]string{
	{AvailabilityOutage, LevelCritical}: "Verifica la alimentación eléctrica y el enlace físico del equipo. Revisa la topología para ver qué servicios dependen de él.",
	{AvailabilityOutage, LevelStable}:   "El equipo volvió a responder. Revisa la causa de la caída (energía, enlace o reinicio) para evitar que se repita.",

	{CPUHigh, LevelLow}:        "Vigila la tendencia de la CPU. Revisa si coincide con respaldos, actualizaciones o picos de tráfico programados.",
	{CPUHigh, LevelStable}:     "La CPU volvió a la normalidad. Revisa qué causó el aumento para evitar que se repita.",
	{CPUVeryHigh, LevelMedium}: "Revisa qué procesos consumen CPU (show processes cpu sorted) y si hay tráfico anormal en las interfaces.",
	{CPUVeryHigh, LevelStable}: "La CPU bajó del nivel muy alto. Revisa qué procesos o qué tráfico la elevaron.",

	{MemoryHigh, LevelLow}:        "Vigila la tendencia de la memoria. Si sigue subiendo, puede haber una fuga de memoria o demasiadas rutas o sesiones.",
	{MemoryHigh, LevelStable}:     "La memoria volvió a la normalidad. Revisa qué causó el aumento para evitar que se repita.",
	{MemoryVeryHigh, LevelMedium}: "Revisa qué procesos usan más memoria (show processes memory sorted). Considera liberar recursos o programar un reinicio controlado.",
	{MemoryVeryHigh, LevelStable}: "La memoria bajó del nivel muy alto. Revisa qué procesos la elevaron.",

	{InterfaceDown, LevelMedium}: "Revisa el cable, el puerto y el equipo del otro extremo. Consulta los errores de la interfaz y la topología para ver qué enlaces se afectan.",
	{InterfaceDown, LevelStable}: "La interfaz volvió a funcionar. Revisa sus contadores de errores para descartar un cable o un puerto dañado.",
}

// Recomendaciones por nivel, para tipos sin texto propio.
var levelRecommendations = map[string]string{
	LevelCritical: "Atiende la alerta de inmediato y da seguimiento al ticket automático.",
	LevelMedium:   "Revisa el equipo pronto y da seguimiento al ticket automático.",
	LevelLow:      "Vigila el equipo; si la situación continúa, la alerta puede subir de nivel.",
	LevelStable:   "El equipo volvió a la normalidad. Revisa la causa para evitar que se repita.",
}

// GenericRecommendation se usa cuando no hay texto ni para el tipo ni para el nivel.
const GenericRecommendation = "Revisa el equipo y el detalle de la alerta en monitor-red."

// Recommendation devuelve el texto para el tipo y el nivel: primero el
// específico, luego el del nivel y al final el genérico. Nunca está vacío.
func Recommendation(alertType, level string) string {
	if text, ok := recommendations[recommendationKey{alertType, level}]; ok {
		return text
	}
	if text, ok := levelRecommendations[level]; ok {
		return text
	}
	return GenericRecommendation
}

// AlertLevels relaciona cada tipo de alerta conocido con el nivel con el que
// se abre. Todos tienen además el aviso estable al resolverse.
var AlertLevels = map[string]string{
	AvailabilityOutage: LevelCritical,
	CPUHigh:            LevelLow,
	CPUVeryHigh:        LevelMedium,
	MemoryHigh:         LevelLow,
	MemoryVeryHigh:     LevelMedium,
	InterfaceDown:      LevelMedium,
}
