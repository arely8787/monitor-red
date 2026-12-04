package dashboard

import (
	"encoding/json"
	"testing"
	"time"
)

func utc(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return t
}

func TestParsePeriod(t *testing.T) {
	for value, want := range map[string]Period{"": periods["dia"], "dia": periods["dia"], "semana": periods["semana"], "mes": periods["mes"]} {
		got, err := ParsePeriod(value)
		if err != nil || got != want {
			t.Errorf("ParsePeriod(%q) = %+v, %v", value, got, err)
		}
	}
	for _, value := range []string{"anio", "DIA", "24h"} {
		if _, err := ParsePeriod(value); err != ErrInvalidPeriod {
			t.Errorf("ParsePeriod(%q) debe fallar, error = %v", value, err)
		}
	}
}

// 2026-12-03T05:30Z son las 23:30 del 2 de diciembre en Ciudad de México
// (UTC-6): el día local todavía es el 2, aunque en UTC ya sea el 3.
func TestWindowCutsAtMexicoMidnight(t *testing.T) {
	now := utc("2026-12-03T05:30:00Z")
	cases := []struct {
		period             string
		first, last, hasta string
	}{
		{"dia", "2026-12-02T06:00:00Z", "2026-12-03T05:00:00Z", "2026-12-03T06:00:00Z"},
		{"semana", "2026-11-26T06:00:00Z", "2026-12-03T00:00:00Z", "2026-12-03T06:00:00Z"},
		{"mes", "2026-11-03T06:00:00Z", "2026-12-02T06:00:00Z", "2026-12-03T06:00:00Z"},
	}
	for _, tc := range cases {
		t.Run(tc.period, func(t *testing.T) {
			period := periods[tc.period]
			starts, end := Window(period, now)
			if len(starts) != period.Points {
				t.Fatalf("puntos = %d, se esperaban %d", len(starts), period.Points)
			}
			if !starts[0].Equal(utc(tc.first)) || !starts[len(starts)-1].Equal(utc(tc.last)) || !end.Equal(utc(tc.hasta)) {
				t.Fatalf("ventana = %s … %s → %s", starts[0], starts[len(starts)-1], end)
			}
			for i, start := range starts {
				if start.Location() != time.UTC {
					t.Fatalf("el inicio %d debe estar en UTC: %s", i, start)
				}
				local := start.In(mexico)
				if local.Minute() != 0 || local.Hour()%period.StepHours != 0 {
					t.Fatalf("el inicio %d no está alineado al reloj de México: %s", i, local)
				}
				next := end
				if i+1 < len(starts) {
					next = starts[i+1]
				}
				if next.Sub(start) != time.Duration(period.StepHours)*time.Hour {
					t.Fatalf("el intervalo %d dura %s", i, next.Sub(start))
				}
			}
		})
	}
}

func TestWindowStartsNewDayAtMexicoMidnight(t *testing.T) {
	// Un minuto antes y justo a la medianoche local del 3 de diciembre.
	before, _ := Window(periods["mes"], utc("2026-12-03T05:59:00Z"))
	after, _ := Window(periods["mes"], utc("2026-12-03T06:00:00Z"))
	if !before[len(before)-1].Equal(utc("2026-12-02T06:00:00Z")) {
		t.Fatalf("antes de medianoche, el día en curso debe ser el 2: %s", before[len(before)-1])
	}
	if !after[len(after)-1].Equal(utc("2026-12-03T06:00:00Z")) {
		t.Fatalf("a medianoche local debe empezar el día 3: %s", after[len(after)-1])
	}
}

func TestBuildSeriesAndSummary(t *testing.T) {
	period := periods["dia"]
	starts, end := Window(period, utc("2026-12-03T05:30:00Z"))
	buckets := make([]Bucket, len(starts))
	buckets[1] = Bucket{Available: 3, Measured: 4}
	buckets[23] = Bucket{Available: 2, Measured: 3}
	var devices Devices
	devices.Count("online", 3)
	devices.Count("offline", 1)
	summary := Build(period, starts, end, Snapshot{Devices: devices, OpenAlerts: 2, Buckets: buckets})

	raw, err := json.Marshal(summary)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Periodo           string
		Desde, Hasta      string
		IntervaloSegundos int
		Equipos           map[string]int
		AlertasAbiertas   int
		Disponibilidad    struct {
			Valor    *float64
			Muestras int
		}
		Serie []struct {
			T        string
			Valor    *float64
			Muestras int
		}
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Periodo != "dia" || got.Desde != "2026-12-02T06:00:00Z" || got.Hasta != "2026-12-03T06:00:00Z" || got.IntervaloSegundos != 3600 || got.AlertasAbiertas != 2 {
		t.Fatalf("encabezado = %s", raw)
	}
	wantDevices := map[string]int{"total": 4, "online": 3, "warning": 0, "offline": 1, "desconocido": 0}
	for key, want := range wantDevices {
		if value, ok := got.Equipos[key]; !ok || value != want {
			t.Errorf("equipos.%s = %d, se esperaba %d", key, value, want)
		}
	}
	if len(got.Serie) != 24 || got.Serie[0].T != "2026-12-02T06:00:00Z" {
		t.Fatalf("serie = %s", raw)
	}
	if got.Serie[0].Valor != nil || got.Serie[0].Muestras != 0 {
		t.Errorf("un intervalo sin mediciones debe ser null, no 0: %+v", got.Serie[0])
	}
	if got.Serie[1].Valor == nil || *got.Serie[1].Valor != 75 || got.Serie[1].Muestras != 4 {
		t.Errorf("intervalo 1 = %+v", got.Serie[1])
	}
	if got.Serie[23].Valor == nil || *got.Serie[23].Valor != 66.67 {
		t.Errorf("redondeo a 2 decimales: %+v", got.Serie[23])
	}
	if got.Disponibilidad.Valor == nil || *got.Disponibilidad.Valor != 71.43 || got.Disponibilidad.Muestras != 7 {
		t.Errorf("disponibilidad = %+v", got.Disponibilidad)
	}

	empty := Build(period, starts, end, Snapshot{})
	if empty.Availability.Value != nil || empty.Availability.Samples != 0 {
		t.Errorf("sin mediciones la disponibilidad debe ser null: %+v", empty.Availability)
	}
}
