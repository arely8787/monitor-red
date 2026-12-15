package alerts

import (
	"strings"
	"testing"
)

// Cada tipo conocido tiene un texto propio para su nivel y para el aviso
// estable; ninguno está vacío ni cae en el genérico.
func TestRecommendationForEveryTypeAndLevel(t *testing.T) {
	known := append([]string{AvailabilityOutage, InterfaceDown}, UsageTypes()...)
	if len(known) != len(AlertLevels) {
		t.Fatalf("AlertLevels debe cubrir todos los tipos: %v", AlertLevels)
	}
	for _, rule := range UsageRules(80, 95) {
		if AlertLevels[rule.Type] != rule.Level {
			t.Fatalf("nivel de %s distinto al de su regla: %s", rule.Type, AlertLevels[rule.Type])
		}
	}
	seen := make(map[string]string)
	for _, alertType := range known {
		level, ok := AlertLevels[alertType]
		if !ok {
			t.Fatalf("falta el nivel de %s", alertType)
		}
		for _, l := range []string{level, LevelStable} {
			text := Recommendation(alertType, l)
			if strings.TrimSpace(text) == "" || text == GenericRecommendation || text == levelRecommendations[l] {
				t.Errorf("%s/%s no tiene recomendación propia: %q", alertType, l, text)
			}
			if !strings.HasSuffix(text, ".") {
				t.Errorf("%s/%s debe terminar en punto: %q", alertType, l, text)
			}
			if other, dup := seen[text]; dup {
				t.Errorf("%s/%s repite el texto de %s", alertType, l, other)
			}
			seen[text] = alertType + "/" + l
		}
	}
}

// Combinaciones sin texto propio: primero el del nivel, luego el genérico.
func TestRecommendationFallbacks(t *testing.T) {
	for _, level := range []string{LevelLow, LevelMedium, LevelCritical, LevelStable} {
		if got := Recommendation("tipo_nuevo", level); got != levelRecommendations[level] || got == "" {
			t.Errorf("tipo desconocido con nivel %s: %q", level, got)
		}
	}
	if got := Recommendation(CPUHigh, LevelCritical); got != levelRecommendations[LevelCritical] {
		t.Errorf("tipo conocido con otro nivel usa el del nivel: %q", got)
	}
	for _, combo := range [][2]string{{"", ""}, {"tipo_nuevo", "otro"}, {AvailabilityOutage, ""}} {
		if got := Recommendation(combo[0], combo[1]); got != GenericRecommendation {
			t.Errorf("%v debe dar la genérica: %q", combo, got)
		}
	}
	if strings.TrimSpace(GenericRecommendation) == "" {
		t.Fatal("la recomendación genérica no puede estar vacía")
	}
}
