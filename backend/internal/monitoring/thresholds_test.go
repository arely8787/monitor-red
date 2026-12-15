package monitoring

import (
	"errors"
	"testing"
)

func TestDefaultAlertThresholdsAreValid(t *testing.T) {
	if err := DefaultAlertThresholds.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestAlertThresholdsValidate(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*AlertThresholds)
		valid bool
	}{
		{"por defecto", func(*AlertThresholds) {}, true},
		{"extremos válidos", func(t *AlertThresholds) { *t = AlertThresholds{2, 100, 100, 1, 100} }, true},
		{"alto 99 y muy alto 100", func(t *AlertThresholds) { t.HighPercent, t.VeryHighPercent = 99, 100 }, true},
		{"alto 0", func(t *AlertThresholds) { t.HighPercent = 0 }, false},
		{"alto 100", func(t *AlertThresholds) { t.HighPercent, t.VeryHighPercent = 100, 100 }, false},
		{"muy alto 101", func(t *AlertThresholds) { t.VeryHighPercent = 101 }, false},
		{"alto igual a muy alto", func(t *AlertThresholds) { t.HighPercent, t.VeryHighPercent = 90, 90 }, false},
		{"alto mayor que muy alto", func(t *AlertThresholds) { t.HighPercent, t.VeryHighPercent = 96, 95 }, false},
		{"muestras para abrir 0", func(t *AlertThresholds) { t.SamplesToOpen = 0 }, false},
		{"muestras para abrir 101", func(t *AlertThresholds) { t.SamplesToOpen = 101 }, false},
		{"margen 0", func(t *AlertThresholds) { t.ResolveMarginPercent = 0 }, false},
		{"margen igual al umbral alto", func(t *AlertThresholds) { t.ResolveMarginPercent = 80 }, false},
		{"margen justo debajo del umbral alto", func(t *AlertThresholds) { t.ResolveMarginPercent = 79 }, true},
		{"muestras para resolver 0", func(t *AlertThresholds) { t.SamplesToResolve = 0 }, false},
		{"muestras para resolver 101", func(t *AlertThresholds) { t.SamplesToResolve = 101 }, false},
	}
	for _, tc := range cases {
		thresholds := DefaultAlertThresholds
		tc.edit(&thresholds)
		err := thresholds.Validate()
		if (err == nil) != tc.valid {
			t.Errorf("%s: válido=%t, error=%v", tc.name, tc.valid, err)
		}
		var validation ValidationError
		if err != nil && (!errors.As(err, &validation) || validation.Message == "") {
			t.Errorf("%s: el error debe ser ValidationError con mensaje: %v", tc.name, err)
		}
	}
}

func TestAlertThresholdsPatchApply(t *testing.T) {
	if !(AlertThresholdsPatch{}).Empty() {
		t.Fatal("un patch sin campos debe estar vacío")
	}
	high, margin := 70, 10
	patch := AlertThresholdsPatch{HighPercent: &high, ResolveMarginPercent: &margin}
	if patch.Empty() {
		t.Fatal("el patch con campos no debe estar vacío")
	}
	got := patch.Apply(DefaultAlertThresholds)
	want := AlertThresholds{HighPercent: 70, VeryHighPercent: 95, SamplesToOpen: 3, ResolveMarginPercent: 10, SamplesToResolve: 2}
	if got != want {
		t.Fatalf("Apply: %+v, se esperaba %+v", got, want)
	}
	if DefaultAlertThresholds.HighPercent != 80 {
		t.Fatal("Apply no debe modificar el original")
	}
}
