package whatsapp

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestReintento(t *testing.T) {
	cases := []struct {
		intentos int
		espera   time.Duration
		final    bool
	}{{1, 30 * time.Second, false}, {2, 60 * time.Second, false}, {3, 0, true}, {4, 0, true}}
	for _, tc := range cases {
		espera, final := Reintento(tc.intentos)
		if espera != tc.espera || final != tc.final {
			t.Errorf("intento %d: espera %s final %t", tc.intentos, espera, final)
		}
	}
}

type colaFalsa struct {
	ajustes     Ajustes
	pendientes  []Pendiente
	enviados    []int64
	descartados int
	errores     map[int64]error
}

func (c *colaFalsa) Ajustes(context.Context) (Ajustes, error) { return c.ajustes, nil }

func (c *colaFalsa) Procesar(ctx context.Context, enviar func(context.Context, Pendiente) (string, error)) (bool, error) {
	if len(c.pendientes) == 0 {
		return false, nil
	}
	p := c.pendientes[0]
	c.pendientes = c.pendientes[1:]
	if _, err := enviar(ctx, p); err != nil {
		c.errores[p.ID] = err
	} else {
		c.enviados = append(c.enviados, p.ID)
	}
	return true, nil
}

func (c *colaFalsa) DescartarPendientes(context.Context, string) (int64, error) {
	n := len(c.pendientes)
	c.descartados += n
	c.pendientes = nil
	return int64(n), nil
}

type enviadorFalso struct {
	falla    error
	telefono []string
	plazo    bool
}

func (e *enviadorFalso) Enviar(ctx context.Context, telefono string, _ Mensaje) (string, error) {
	_, e.plazo = ctx.Deadline()
	e.telefono = append(e.telefono, telefono)
	return "wamid.x", e.falla
}

func pendientes(n int) []Pendiente {
	list := make([]Pendiente, n)
	for i := range list {
		list[i] = Pendiente{ID: int64(i + 1), Telefono: "+527711234567"}
	}
	return list
}

func TestCicloEnviaHastaElLote(t *testing.T) {
	cola := &colaFalsa{ajustes: Ajustes{Activo: true}, pendientes: pendientes(5), errores: map[int64]error{}}
	enviador := &enviadorFalso{}
	w := Worker{Cola: cola, Enviador: enviador, Lote: 3, Logf: t.Logf}
	n, err := w.Ciclo(context.Background())
	if err != nil || n != 3 || len(cola.enviados) != 3 || len(cola.pendientes) != 2 {
		t.Fatalf("primer ciclo: %d %v, enviados %v", n, err, cola.enviados)
	}
	if !enviador.plazo {
		t.Fatal("cada envío debe tener tiempo límite")
	}
	if n, _ := w.Ciclo(context.Background()); n != 2 || len(cola.enviados) != 5 {
		t.Fatalf("segundo ciclo: %d, enviados %v", n, cola.enviados)
	}
}

func TestCicloConSwitchApagadoNoEnvia(t *testing.T) {
	cola := &colaFalsa{ajustes: Ajustes{Activo: false}, pendientes: pendientes(2), errores: map[int64]error{}}
	enviador := &enviadorFalso{}
	w := Worker{Cola: cola, Enviador: enviador, Logf: t.Logf}
	if n, err := w.Ciclo(context.Background()); n != 0 || err != nil {
		t.Fatalf("%d %v", n, err)
	}
	if len(enviador.telefono) != 0 || cola.descartados != 2 {
		t.Fatalf("con el switch apagado no se envía y se descartan los pendientes: %v %d", enviador.telefono, cola.descartados)
	}
}

func TestCicloEntregaErroresALaCola(t *testing.T) {
	cola := &colaFalsa{ajustes: Ajustes{Activo: true}, pendientes: pendientes(2), errores: map[int64]error{}}
	w := Worker{Cola: cola, Enviador: &enviadorFalso{falla: errors.New("número no autorizado")}, Logf: t.Logf}
	if n, err := w.Ciclo(context.Background()); n != 2 || err != nil || len(cola.errores) != 2 {
		t.Fatalf("los fallos de envío no detienen el ciclo: %d %v %v", n, err, cola.errores)
	}
}
