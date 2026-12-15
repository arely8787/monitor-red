package whatsapp

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"monitor-red/backend/internal/alerts"
)

// 14/12/2026 04:15 UTC son las 22:15 del 13/12 en Ciudad de México (UTC−6).
var horaUTC = time.Date(2026, 12, 14, 4, 15, 0, 0, time.UTC)

func TestArmarMensajeCritico(t *testing.T) {
	msg, err := ArmarMensaje(Aviso{
		Nivel: alerts.LevelCritical, Tipo: alerts.AvailabilityOutage,
		Dispositivo: "Router-Core", IP: "192.168.1.1", Hora: horaUTC,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "🔴 Alerta CRÍTICA — monitor-red\n" +
		"Dispositivo: Router-Core (192.168.1.1)\n" +
		"Descripción: El dispositivo no responde.\n" +
		"Hora: 13/12/2026 22:15\n" +
		"Recomendación: " + alerts.Recommendation(alerts.AvailabilityOutage, alerts.LevelCritical)
	if msg.Texto != want {
		t.Fatalf("texto:\n%s\nse esperaba:\n%s", msg.Texto, want)
	}
	params := []string{"🔴 Crítico", "Router-Core (192.168.1.1)", "El dispositivo no responde.", "13/12/2026 22:15",
		alerts.Recommendation(alerts.AvailabilityOutage, alerts.LevelCritical)}
	if len(msg.Parametros) != len(params) {
		t.Fatalf("parámetros: %q", msg.Parametros)
	}
	for i := range params {
		if msg.Parametros[i] != params[i] {
			t.Fatalf("parámetro %d: %q, se esperaba %q", i+1, msg.Parametros[i], params[i])
		}
	}
}

func TestArmarMensajeCadaNivel(t *testing.T) {
	cases := []struct {
		aviso       Aviso
		encabezado  string
		descripcion string
	}{
		{Aviso{Nivel: alerts.LevelLow, Tipo: alerts.CPUHigh, Dispositivo: "R1"}, "🟡 Alerta de nivel BAJO — monitor-red",
			"El uso de CPU superó el umbral alto varias muestras seguidas."},
		{Aviso{Nivel: alerts.LevelMedium, Tipo: alerts.MemoryVeryHigh, Dispositivo: "R1"}, "🟠 Alerta de nivel MEDIO — monitor-red",
			"El uso de memoria superó el umbral muy alto varias muestras seguidas."},
		{Aviso{Nivel: alerts.LevelMedium, Tipo: alerts.InterfaceDown, Dispositivo: "SW1", Interfaz: "Gi2"}, "🟠 Alerta de nivel MEDIO — monitor-red",
			"La interfaz Gi2 dejó de funcionar."},
		{Aviso{Nivel: alerts.LevelStable, Tipo: alerts.InterfaceDown, Dispositivo: "SW1", Interfaz: "Gi2"}, "🟢 ESTABLE: alerta resuelta — monitor-red",
			"La interfaz Gi2 volvió a funcionar."},
		{Aviso{Nivel: alerts.LevelStable, Tipo: alerts.AvailabilityOutage, Dispositivo: "R1"}, "🟢 ESTABLE: alerta resuelta — monitor-red",
			"El dispositivo volvió a responder."},
		{Aviso{Nivel: alerts.LevelMedium, Tipo: alerts.CPUVeryHigh, Dispositivo: "R1", Descripcion: "  La CPU está al 98 %.  "},
			"🟠 Alerta de nivel MEDIO — monitor-red", "La CPU está al 98 %."},
		{Aviso{Nivel: alerts.LevelLow, Tipo: "tipo_nuevo", Dispositivo: ""}, "🟡 Alerta de nivel BAJO — monitor-red", "Se abrió una alerta."},
	}
	for _, tc := range cases {
		tc.aviso.Hora = horaUTC
		msg, err := ArmarMensaje(tc.aviso)
		if err != nil {
			t.Fatalf("%+v: %v", tc.aviso, err)
		}
		lines := strings.Split(msg.Texto, "\n")
		if len(lines) != 5 || lines[0] != tc.encabezado || lines[2] != "Descripción: "+tc.descripcion {
			t.Errorf("%s/%s:\n%s", tc.aviso.Tipo, tc.aviso.Nivel, msg.Texto)
		}
		if rec := alerts.Recommendation(tc.aviso.Tipo, tc.aviso.Nivel); lines[4] != "Recomendación: "+rec || msg.Parametros[4] != rec {
			t.Errorf("%s/%s: recomendación incorrecta: %q", tc.aviso.Tipo, tc.aviso.Nivel, lines[4])
		}
		if msg.Parametros[0] != NombresNivel[tc.aviso.Nivel] || msg.Parametros[2] != tc.descripcion {
			t.Errorf("%s/%s: parámetros %q", tc.aviso.Tipo, tc.aviso.Nivel, msg.Parametros)
		}
	}
}

// La hora sale en Ciudad de México sin importar la zona de entrada.
func TestFormatearHora(t *testing.T) {
	cases := map[string]time.Time{
		"13/12/2026 22:15": horaUTC,
		"01/01/2027 00:00": time.Date(2027, 1, 1, 6, 0, 0, 0, time.UTC),
		"30/06/2026 12:00": time.Date(2026, 6, 30, 18, 0, 0, 0, time.UTC), // sin horario de verano desde 2022
		"13/12/2026 23:15": time.Date(2026, 12, 14, 0, 15, 0, 0, time.FixedZone("EST", -5*3600)),
	}
	for want, at := range cases {
		if got := FormatearHora(at); got != want {
			t.Errorf("%s: %s, se esperaba %s", at, got, want)
		}
	}
}

func TestArmarMensajeErrores(t *testing.T) {
	if _, err := ArmarMensaje(Aviso{Nivel: "critica", Tipo: alerts.AvailabilityOutage, Hora: horaUTC}); err == nil {
		t.Error("un nivel desconocido debe dar error")
	}
	if _, err := ArmarMensaje(Aviso{Nivel: alerts.LevelCritical, Tipo: alerts.AvailabilityOutage}); err == nil {
		t.Error("un aviso sin hora debe dar error")
	}
}

// Meta rechaza variables con saltos de línea, tabuladores o muchos espacios.
func TestParametrosPlantillaLimpios(t *testing.T) {
	msg, err := ArmarMensaje(Aviso{
		Nivel: alerts.LevelMedium, Tipo: alerts.InterfaceDown, Hora: horaUTC, Interfaz: "Gi2",
		Dispositivo: "Router\ncon\tsaltos      y espacios", Descripcion: strings.Repeat("larga ", 100),
	})
	if err != nil {
		t.Fatal(err)
	}
	if msg.Parametros[1] != "Router con saltos y espacios" {
		t.Fatalf("dispositivo sin limpiar: %q", msg.Parametros[1])
	}
	for i, p := range msg.Parametros {
		if strings.ContainsAny(p, "\n\t") || strings.Contains(p, "  ") || utf8.RuneCountInString(p) > LongitudMaximaParametro || p == "" {
			t.Errorf("parámetro %d inválido para Meta: %q", i+1, p)
		}
	}
	if !strings.HasSuffix(msg.Parametros[2], "…") {
		t.Errorf("la descripción larga debe recortarse: %q", msg.Parametros[2])
	}
	// Las recomendaciones del catálogo caben sin recortarse.
	for alertType, level := range alerts.AlertLevels {
		for _, l := range []string{level, alerts.LevelStable} {
			if rec := alerts.Recommendation(alertType, l); utf8.RuneCountInString(rec) > LongitudMaximaParametro {
				t.Errorf("%s/%s: la recomendación se recortaría (%d caracteres)", alertType, l, utf8.RuneCountInString(rec))
			}
		}
	}
}
