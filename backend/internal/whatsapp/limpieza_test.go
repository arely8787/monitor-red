package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

type historialFalso struct {
	dias       []int
	resultados []func() (Limpieza, error)
	terminar   context.CancelFunc
}

func (h *historialFalso) Limpiar(_ context.Context, dias int) (Limpieza, error) {
	r := h.resultados[len(h.dias)]
	h.dias = append(h.dias, dias)
	if len(h.dias) == len(h.resultados) {
		h.terminar()
	}
	return r()
}

// Revisa al arrancar y en cada intervalo; un error no la detiene y solo avisa
// cuando de verdad limpió.
func TestLimpiadorRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	h := &historialFalso{terminar: cancel, resultados: []func() (Limpieza, error){
		func() (Limpieza, error) { return Limpieza{}, errors.New("sin conexión") },
		func() (Limpieza, error) { return Limpieza{Ejecutada: true, Eliminados: 7}, nil },
		func() (Limpieza, error) { return Limpieza{}, nil },
	}}
	var salida []string
	Limpiador{Historial: h, RetencionDias: 90, Intervalo: time.Millisecond,
		Logf: func(f string, a ...any) { salida = append(salida, fmt.Sprintf(f, a...)) }}.Run(ctx)
	if !reflect.DeepEqual(h.dias, []int{90, 90, 90}) {
		t.Fatalf("revisiones: %v", h.dias)
	}
	if !reflect.DeepEqual(salida, []string{
		"whatsapp: error al limpiar el historial: sin conexión",
		"whatsapp: limpieza del historial: 7 registros con más de 90 días eliminados",
	}) {
		t.Fatalf("salida: %q", salida)
	}
}
