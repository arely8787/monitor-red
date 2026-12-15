package whatsapp

import (
	"slices"
	"testing"
)

func TestCambiosAjustesValidar(t *testing.T) {
	for _, tc := range []struct {
		nombre  string
		cambios CambiosAjustes
		valido  bool
	}{
		{"vacío", CambiosAjustes{}, false},
		{"switch", CambiosAjustes{Activo: new(false)}, true},
		{"antispam cero", CambiosAjustes{AntispamMinutos: new(0)}, true},
		{"antispam máximo", CambiosAjustes{AntispamMinutos: new(1440)}, true},
		{"antispam negativo", CambiosAjustes{AntispamMinutos: new(-1)}, false},
		{"antispam excesivo", CambiosAjustes{AntispamMinutos: new(1441)}, false},
		{"un nivel", CambiosAjustes{Niveles: &[]string{"critico"}}, true},
		{"sin niveles", CambiosAjustes{Niveles: &[]string{}}, false},
		{"solo estable", CambiosAjustes{Niveles: &[]string{"estable"}}, false},
		{"nivel desconocido", CambiosAjustes{Niveles: &[]string{"critico", "critica"}}, false},
	} {
		if err := tc.cambios.Validar(); (err == nil) != tc.valido {
			t.Errorf("%s: %v", tc.nombre, err)
		}
	}
	c := CambiosAjustes{Niveles: &[]string{"estable", "critico", "bajo", "critico"}}
	if err := c.Validar(); err != nil || !slices.Equal(*c.Niveles, []string{"bajo", "critico", "estable"}) {
		t.Fatalf("niveles sin ordenar: %v, %v", *c.Niveles, err)
	}
}

func TestAjustesAvisa(t *testing.T) {
	a := Ajustes{Activo: true, Niveles: []string{"medio", "estable"}}
	if !a.Avisa("medio") || !a.Avisa("estable") || a.Avisa("bajo") {
		t.Fatal("niveles mal aplicados")
	}
	if a.Activo = false; a.Avisa("medio") {
		t.Fatal("con el switch apagado no se avisa")
	}
}
