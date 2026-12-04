package monitoring

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"monitor-red/backend/internal/devices"
)

type AvailabilitySample struct {
	ID             int64     `json:"id"`
	DeviceID       int64     `json:"deviceId"`
	SampledAt      time.Time `json:"sampledAt"`
	Available      *bool     `json:"available"`
	DiagnosticCode *string   `json:"diagnosticCode"`
	// Mediciones RESTCONF; null si no se midieron (equipos ping, fallos o
	// muestras anteriores a la Tarea 9).
	CPU        *int        `json:"cpu"`
	Memory     *Memory     `json:"memoria"`
	Interfaces []Interface `json:"interfaces"`
}

type CurrentAvailability struct {
	DeviceID int64               `json:"deviceId"`
	State    string              `json:"estado"`
	Latest   *AvailabilitySample `json:"latest"`
}

type HistoryQuery struct {
	From, Until *time.Time
	Limit       int
}

type AvailabilityReader interface {
	CurrentAvailability(context.Context, int64) (CurrentAvailability, error)
	AvailabilityHistory(context.Context, int64, HistoryQuery) ([]AvailabilitySample, error)
}

type AvailabilityStore interface {
	devices.ProbeTargets
	RecordAvailability(context.Context, devices.ProbeTarget, AvailabilitySample, string, int) error
}

type probeRunner interface {
	Observe(context.Context, devices.ProbeTarget) Result
}

type AvailabilityCollector struct {
	store       AvailabilityStore
	prober      probeRunner
	ids         []int64
	settings    SettingsSource
	concurrency int
}

func NewAvailabilityCollector(store AvailabilityStore, prober probeRunner, ids []int64, settings SettingsSource, concurrency int) *AvailabilityCollector {
	return &AvailabilityCollector{store: store, prober: prober, ids: append([]int64(nil), ids...), settings: settings, concurrency: concurrency}
}

// Run completes one bounded cycle before waiting for the next. Cancellation
// propagates to DNS, network probes and writes before Run returns.
func (c *AvailabilityCollector) Run(ctx context.Context) {
	var finished time.Time
	for ctx.Err() == nil {
		settings, changed := c.settings.Snapshot()
		if !finished.IsZero() {
			wait := time.Until(finished.Add(settings.Interval))
			if wait > 0 {
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
				case <-changed:
				case <-timer.C:
				}
				timer.Stop()
				continue
			}
		}
		c.cycle(ctx, settings)
		finished = time.Now()
	}
}

func (c *AvailabilityCollector) cycle(ctx context.Context, settings Settings) {
	jobs := make(chan int64)
	var workers sync.WaitGroup
	for range min(c.concurrency, len(c.ids)) {
		workers.Go(func() {
			for id := range jobs {
				if ctx.Err() != nil {
					return
				}
				c.collect(ctx, id, settings.FailureThreshold)
			}
		})
	}
	defer workers.Wait()
	defer close(jobs)
	for _, id := range c.ids {
		select {
		case <-ctx.Done():
			return
		case jobs <- id:
		}
	}
}

func (c *AvailabilityCollector) collect(ctx context.Context, id int64, threshold int) {
	dbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	target, err := c.store.ProbeTarget(dbCtx, id)
	cancel()
	if err != nil {
		if ctx.Err() == nil && !errors.Is(err, devices.ErrNotFound) {
			log.Printf("monitoreo: no se pudo consultar el dispositivo %d", id)
		}
		return
	}
	if target.Method != "ping" && target.Method != "restconf" {
		return
	}
	result := c.prober.Observe(ctx, target)
	if ctx.Err() != nil || result.Code == "busy" {
		return
	}
	sample, state := observation(id, result, time.Now().UTC())
	dbCtx, cancel = context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := c.store.RecordAvailability(dbCtx, target, sample, state, threshold); err != nil && ctx.Err() == nil {
		log.Printf("monitoreo: no se pudo guardar la muestra del dispositivo %d", id)
	}
}

func observation(id int64, result Result, sampledAt time.Time) (AvailabilitySample, string) {
	sample := AvailabilitySample{DeviceID: id, SampledAt: sampledAt, DiagnosticCode: &result.Code}
	if result.Metrics != nil {
		sample.CPU, sample.Memory, sample.Interfaces = result.Metrics.CPU, result.Metrics.Memory, result.Metrics.Interfaces
	}
	switch result.Code {
	case "ok":
		available := true
		sample.Available = &available
		return sample, "online"
	case "unreachable", "timeout":
		available := false
		sample.Available = &available
		return sample, "offline"
	default:
		return sample, "warning"
	}
}
