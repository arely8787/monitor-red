package alerts

import "testing"

func TestShouldOpenAndResolve(t *testing.T) {
	h := UsageHysteresis{SamplesToOpen: 3, ResolveMargin: 5, SamplesToResolve: 2}
	cases := []struct {
		name          string
		recent        []float64 // la más reciente primero
		open, resolve bool
	}{
		{"pocas muestras", []float64{90, 90}, false, false},
		{"tres seguidas sobre el umbral", []float64{80, 85, 99}, true, false},
		{"una por debajo rompe la racha", []float64{90, 79.9, 90, 90}, false, false},
		{"la vieja no cuenta", []float64{81, 82, 83, 10}, true, false},
		{"dentro del margen no resuelve", []float64{76, 75, 77}, false, false},
		{"justo en umbral − margen no resuelve", []float64{75, 74}, false, false},
		{"dos seguidas bajo umbral − margen", []float64{74.9, 60, 99}, false, true},
		{"una sola bajo el margen no basta", []float64{70, 78}, false, false},
	}
	for _, tc := range cases {
		if got := ShouldOpen(tc.recent, 80, h); got != tc.open {
			t.Errorf("%s: abrir=%t, se esperaba %t", tc.name, got, tc.open)
		}
		if got := ShouldResolve(tc.recent, 80, h); got != tc.resolve {
			t.Errorf("%s: resolver=%t, se esperaba %t", tc.name, got, tc.resolve)
		}
	}
	if ShouldOpen(nil, 80, UsageHysteresis{}) || ShouldResolve(nil, 80, UsageHysteresis{}) {
		t.Fatal("sin muestras configuradas no se decide nada")
	}
}

func TestUsageRules(t *testing.T) {
	rules := UsageRules(80, 95)
	if len(rules) != len(UsageTypes()) {
		t.Fatalf("una regla por tipo: %+v", rules)
	}
	for i, rule := range rules {
		if rule.Type != UsageTypes()[i] || !ValidLevel(rule.Level) {
			t.Fatalf("regla inválida: %+v", rule)
		}
		veryHigh := rule.Type == CPUVeryHigh || rule.Type == MemoryVeryHigh
		if rule.Ticket() != veryHigh || (veryHigh && rule.Threshold != 95) || (!veryHigh && rule.Threshold != 80) {
			t.Fatalf("nivel, umbral o ticket incorrectos: %+v", rule)
		}
	}
}
