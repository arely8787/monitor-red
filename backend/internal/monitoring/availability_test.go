package monitoring

import (
	"context"
	"sync"
	"testing"
	"time"

	"monitor-red/backend/internal/devices"
)

type availabilityFixture struct {
	mu      sync.Mutex
	samples []AvailabilitySample
	states  []string
}

func (f *availabilityFixture) ProbeTarget(_ context.Context, id int64) (devices.ProbeTarget, error) {
	return devices.ProbeTarget{DeviceID: id, Method: "ping"}, nil
}

func (f *availabilityFixture) RecordAvailability(_ context.Context, _ devices.ProbeTarget, sample AvailabilitySample, state string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.samples = append(f.samples, sample)
	f.states = append(f.states, state)
	return nil
}

type probeFunc func(context.Context, devices.ProbeTarget) Result

func (p probeFunc) Observe(ctx context.Context, target devices.ProbeTarget) Result {
	return p(ctx, target)
}

func TestAvailabilityClassification(t *testing.T) {
	for _, tc := range []struct {
		code, state string
		available   *bool
	}{
		{"ok", "online", new(true)},
		{"timeout", "offline", new(false)},
		{"unreachable", "offline", new(false)},
		{"authentication", "warning", nil},
		{"tls", "warning", nil},
		{"destination_denied", "warning", nil},
	} {
		t.Run(tc.code, func(t *testing.T) {
			f := &availabilityFixture{}
			collector := NewAvailabilityCollector(f, probeFunc(func(context.Context, devices.ProbeTarget) Result { return Result{Code: tc.code} }), []int64{5}, time.Second, 1)
			collector.cycle(t.Context())
			if len(f.samples) != 1 || f.states[0] != tc.state {
				t.Fatalf("unexpected observation: %+v %v", f.samples, f.states)
			}
			s := f.samples[0]
			if s.DeviceID != 5 || s.SampledAt.IsZero() || s.DiagnosticCode == nil || *s.DiagnosticCode != tc.code {
				t.Fatalf("unexpected sample: %+v", s)
			}
			if (tc.available == nil) != (s.Available == nil) || (tc.available != nil && *tc.available != *s.Available) {
				t.Fatal("unexpected availability value")
			}
		})
	}
}

func TestCollectorConcurrencyAndShutdown(t *testing.T) {
	const workers = 2
	f := &availabilityFixture{}
	started := make(chan int64, 4)
	prober := probeFunc(func(ctx context.Context, target devices.ProbeTarget) Result {
		started <- target.DeviceID
		<-ctx.Done()
		return Result{Code: "timeout"}
	})
	collector := NewAvailabilityCollector(f, prober, []int64{1, 2, 3, 4}, time.Millisecond, workers)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); collector.Run(ctx) }()
	for range workers {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("collector did not start the expected workers")
		}
	}
	select {
	case <-started:
		t.Fatal("collector exceeded concurrency")
	case <-time.After(25 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("collector did not stop")
	}
	if len(f.samples) != 0 || len(started) != 0 {
		t.Fatal("collector wrote a canceled observation or started another probe")
	}
}

func TestCollectorStoresMetrics(t *testing.T) {
	cpu := 7
	metrics := &Metrics{CPU: &cpu, Memory: &Memory{Percent: 28.3}, Interfaces: []Interface{{Name: "GigabitEthernet1"}}}
	f := &availabilityFixture{}
	prober := probeFunc(func(context.Context, devices.ProbeTarget) Result { return Result{Code: "ok", Metrics: metrics} })
	NewAvailabilityCollector(f, prober, []int64{1}, time.Second, 1).cycle(t.Context())
	s := f.samples[0]
	if s.CPU == nil || *s.CPU != 7 || s.Memory == nil || s.Memory.Percent != 28.3 || len(s.Interfaces) != 1 {
		t.Fatalf("la muestra debe llevar las métricas: %+v", s)
	}

	f = &availabilityFixture{}
	NewAvailabilityCollector(f, probeFunc(func(context.Context, devices.ProbeTarget) Result { return Result{Code: "timeout"} }), []int64{1}, time.Second, 1).cycle(t.Context())
	if s := f.samples[0]; s.CPU != nil || s.Memory != nil || s.Interfaces != nil {
		t.Fatalf("sin métricas los campos quedan null: %+v", s)
	}
}
