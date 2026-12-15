package whatsapp

import (
	"context"
	"log"
	"time"
)

// Reintentos del envío: hasta MaxIntentos, con espera creciente (30 s y 60 s).
const MaxIntentos = 3

// EsperaBase es la espera tras el primer intento fallido; se duplica en cada uno.
const EsperaBase = 30 * time.Second

// Reintento decide qué pasa tras el intento número n fallido (desde 1):
// esperar y reintentar, o dejar la fila como fallida (final).
func Reintento(intentos int) (espera time.Duration, final bool) {
	if intentos >= MaxIntentos {
		return 0, true
	}
	return EsperaBase << (max(intentos, 1) - 1), false
}

// MotivoDesactivado queda en ultimo_error de los mensajes pendientes cuando el
// switch global está apagado.
const MotivoDesactivado = "No se envió: las notificaciones por WhatsApp estaban desactivadas."

// Ajustes de WhatsApp guardados en PostgreSQL.
type Ajustes struct {
	Activo          bool
	AntispamMinutos int
}

// Pendiente es un mensaje listo para enviarse.
type Pendiente struct {
	ID       int64
	Telefono string
	Mensaje  Mensaje
	Intentos int
}

// Cola es el historial de notificaciones visto por el worker de envío.
type Cola interface {
	// Ajustes se leen de la base en cada ciclo, así app1 y app2 respetan el
	// mismo switch.
	Ajustes(context.Context) (Ajustes, error)
	// Procesar bloquea la siguiente fila pendiente y lista con FOR UPDATE SKIP
	// LOCKED (otra réplica no puede tomarla), llama a enviar y guarda el
	// resultado en la misma transacción. Devuelve false si no había ninguna.
	Procesar(ctx context.Context, enviar func(context.Context, Pendiente) (idExterno string, err error)) (bool, error)
	// DescartarPendientes marca como fallidas las filas pendientes.
	DescartarPendientes(ctx context.Context, motivo string) (int64, error)
}

// Worker envía los mensajes pendientes sin frenar el monitoreo: corre aparte y
// el monitoreo solo inserta filas. Puede correr en varias réplicas a la vez.
type Worker struct {
	Cola     Cola
	Enviador Enviador
	// Intervalo entre ciclos; 0 usa 5 segundos.
	Intervalo time.Duration
	// Lote es el máximo de mensajes por ciclo; 0 usa 50.
	Lote int
	// TiempoEnvio limita cada envío; 0 usa 15 segundos.
	TiempoEnvio time.Duration
	// Logf permite capturar la salida en pruebas; nil usa log.Printf.
	Logf func(format string, args ...any)
}

func (w Worker) logf(format string, args ...any) {
	if w.Logf != nil {
		w.Logf(format, args...)
		return
	}
	log.Printf(format, args...)
}

// Run repite Ciclo hasta que se cancela el contexto.
func (w Worker) Run(ctx context.Context) {
	intervalo := w.Intervalo
	if intervalo <= 0 {
		intervalo = 5 * time.Second
	}
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()
	for {
		if _, err := w.Ciclo(ctx); err != nil && ctx.Err() == nil {
			w.logf("whatsapp: error en la cola de envío: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Ciclo lee los ajustes y envía hasta Lote mensajes. Con el switch apagado no
// envía nada y marca los pendientes como fallidos con MotivoDesactivado.
func (w Worker) Ciclo(ctx context.Context) (procesados int, err error) {
	ajustes, err := w.Cola.Ajustes(ctx)
	if err != nil {
		return 0, err
	}
	if !ajustes.Activo {
		descartados, err := w.Cola.DescartarPendientes(ctx, MotivoDesactivado)
		if descartados > 0 {
			w.logf("whatsapp: %d mensajes pendientes no se enviaron porque las notificaciones están desactivadas", descartados)
		}
		return 0, err
	}
	lote, tiempo := w.Lote, w.TiempoEnvio
	if lote <= 0 {
		lote = 50
	}
	if tiempo <= 0 {
		tiempo = 15 * time.Second
	}
	enviar := func(ctx context.Context, p Pendiente) (string, error) {
		ctx, cancel := context.WithTimeout(ctx, tiempo)
		defer cancel()
		return w.Enviador.Enviar(ctx, p.Telefono, p.Mensaje)
	}
	for procesados < lote {
		hubo, err := w.Cola.Procesar(ctx, enviar)
		if err != nil || !hubo {
			return procesados, err
		}
		procesados++
	}
	return procesados, nil
}
