package whatsapp

import (
	"context"
	"log"
	"time"
)

// Limpieza es el resultado de un intento de limpiar el historial. Ejecutada es
// false si ya se hizo hoy o si la está haciendo la otra réplica.
type Limpieza struct {
	Ejecutada  bool
	Eliminados int64
}

// Historial borra los registros viejos, como máximo una vez al día entre todas
// las réplicas.
type Historial interface {
	Limpiar(ctx context.Context, dias int) (Limpieza, error)
}

// Limpiador aplica la retención del historial. Corre en cada réplica: revisa al
// arrancar y cada Intervalo si falta la limpieza del día, así un reinicio o un
// error solo la retrasan.
type Limpiador struct {
	Historial     Historial
	RetencionDias int
	// Intervalo entre revisiones; 0 usa 1 hora.
	Intervalo time.Duration
	// Logf permite capturar la salida en pruebas; nil usa log.Printf.
	Logf func(format string, args ...any)
}

// Run repite la revisión hasta que se cancela el contexto.
func (l Limpiador) Run(ctx context.Context) {
	logf, intervalo := l.Logf, l.Intervalo
	if logf == nil {
		logf = log.Printf
	}
	if intervalo <= 0 {
		intervalo = time.Hour
	}
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()
	for {
		r, err := l.Historial.Limpiar(ctx, l.RetencionDias)
		switch {
		case err != nil && ctx.Err() == nil:
			logf("whatsapp: error al limpiar el historial: %v", err)
		case err == nil && r.Ejecutada:
			logf("whatsapp: limpieza del historial: %d registros con más de %d días eliminados", r.Eliminados, l.RetencionDias)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
