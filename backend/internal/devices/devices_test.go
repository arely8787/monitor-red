package devices

import "testing"

func TestValidate(t *testing.T) {
	valid := Input{Nombre: "Core Router", IP: "router.example.test", Tipo: "router", Metodo: "snmp"}
	if err := Validate(&valid); err != nil {
		t.Fatalf("entrada válida rechazada: %v", err)
	}

	cases := []struct {
		name  string
		input Input
	}{
		{"sin nombre", Input{IP: "10.0.0.1", Tipo: "router", Metodo: "ping"}},
		{"host inválido", Input{Nombre: "x", IP: "bad host", Tipo: "router", Metodo: "ping"}},
		{"tipo inválido", Input{Nombre: "x", IP: "10.0.0.1", Tipo: "firewall", Metodo: "ping"}},
		{"método inválido", Input{Nombre: "x", IP: "10.0.0.1", Tipo: "router", Metodo: "ssh"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := Validate(&tc.input); err == nil {
				t.Fatal("se esperaba un error de validación")
			}
		})
	}
}
