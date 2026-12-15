package whatsapp

import (
	"strings"
	"testing"
	"time"
)

func TestCambiosValidar(t *testing.T) {
	for _, tc := range []struct {
		nombre       string
		estado, nota *string
		valido       bool
	}{
		{"vacío", nil, nil, false},
		{"estado", new("en_revision"), nil, true},
		{"estado desconocido", new("cerrada"), nil, false},
		{"borrar la nota", nil, new(""), true},
		{"nota en el límite", nil, new(strings.Repeat("ñ", 2000)), true},
		{"nota larga", nil, new(strings.Repeat("ñ", 2001)), false},
		{"nota con nulo", nil, new("a\x00b"), false},
	} {
		c := Cambios{EstadoAtencion: tc.estado, Nota: tc.nota}
		if err := c.Validar(); (err == nil) != tc.valido {
			t.Errorf("%s: %v", tc.nombre, err)
		}
	}
	c := Cambios{Nota: new("  revisado \n")}
	if err := c.Validar(); err != nil || *c.Nota != "revisado" {
		t.Fatalf("nota sin recortar: %q, %v", *c.Nota, err)
	}
}

// La prueba usa la misma plantilla: cinco variables que Meta acepte.
func TestArmarPrueba(t *testing.T) {
	msg := ArmarPrueba(time.Date(2026, 12, 15, 18, 30, 0, 0, time.UTC))
	if len(msg.Parametros) != 5 || msg.Parametros[3] != "15/12/2026 12:30" || !strings.HasPrefix(msg.Texto, "🟢 Mensaje de prueba") {
		t.Fatalf("mensaje de prueba: %+v", msg)
	}
	for _, p := range msg.Parametros {
		if p == "" || p != parametroPlantilla(p) {
			t.Errorf("variable no válida para la plantilla: %q", p)
		}
	}
}
