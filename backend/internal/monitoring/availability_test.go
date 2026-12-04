package monitoring

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"monitor-red/backend/internal/devices"
)

type availabilityFixture struct {
	mu         sync.Mutex
	samples    []AvailabilitySample
	states     []string
	thresholds []int
}

func (f *availabilityFixture) ProbeTarget(_ context.Context, id int64) (devices.ProbeTarget, error) {
	return devices.ProbeTarget{DeviceID: id, Method: "ping"}, nil
}

func (f *availabilityFixture) RecordAvailability(_ context.Context, _ devices.ProbeTarget, sample AvailabilitySample, state string, threshold int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.samples = append(f.samples, sample)
	f.states = append(f.states, state)
	f.thresholds = append(f.thresholds, threshold)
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
			collector := NewAvailabilityCollector(f, probeFunc(func(context.Context, devices.ProbeTarget) Result { return Result{Code: tc.code} }), []int64{5}, fixedSettings{Interval: time.Second}, 1)
			collector.cycle(t.Context(), Settings{})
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
	collector := NewAvailabilityCollector(f, prober, []int64{1, 2, 3, 4}, fixedSettings{Interval: time.Millisecond}, workers)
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
	NewAvailabilityCollector(f, prober, []int64{1}, fixedSettings{Interval: time.Second}, 1).cycle(t.Context(), Settings{})
	s := f.samples[0]
	if s.CPU == nil || *s.CPU != 7 || s.Memory == nil || s.Memory.Percent != 28.3 || len(s.Interfaces) != 1 {
		t.Fatalf("la muestra debe llevar las métricas: %+v", s)
	}

	f = &availabilityFixture{}
	NewAvailabilityCollector(f, probeFunc(func(context.Context, devices.ProbeTarget) Result { return Result{Code: "timeout"} }), []int64{1}, fixedSettings{Interval: time.Second}, 1).cycle(t.Context(), Settings{})
	if s := f.samples[0]; s.CPU != nil || s.Memory != nil || s.Interfaces != nil {
		t.Fatalf("sin métricas los campos quedan null: %+v", s)
	}
}

type fixedSettings Settings

func (s fixedSettings) Snapshot() (Settings, <-chan struct{}) { return Settings(s), nil }

type mutableSettings struct {
	mu       sync.Mutex
	settings Settings
	changed  chan struct{}
}

func (s *mutableSettings) Snapshot() (Settings, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings, s.changed
}

func (s *mutableSettings) set(settings Settings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings = settings
	close(s.changed)
	s.changed = make(chan struct{})
}

func TestCollectorAppliesSettingsBetweenCycles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &availabilityFixture{}
		settings := &mutableSettings{settings: Settings{Interval: time.Hour, FailureThreshold: 3}, changed: make(chan struct{})}
		started := make(chan int64, 2)
		release := make(chan struct{})
		prober := probeFunc(func(ctx context.Context, target devices.ProbeTarget) Result {
			started <- target.DeviceID
			select {
			case <-release:
			case <-ctx.Done():
			}
			return Result{Code: "timeout"}
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan struct{})
		collector := NewAvailabilityCollector(f, prober, []int64{1, 2}, settings, 1)
		go func() {
			defer close(done)
			collector.Run(ctx)
		}()

		if id := <-started; id != 1 {
			t.Fatalf("primer equipo: %d", id)
		}
		settings.set(Settings{Interval: time.Hour, FailureThreshold: 4})
		time.Sleep(2 * time.Hour)
		if len(started) != 0 {
			t.Fatal("se solapó un ciclo con una sonda en curso")
		}
		release <- struct{}{}
		if id := <-started; id != 2 {
			t.Fatalf("segundo equipo: %d", id)
		}
		release <- struct{}{}
		synctest.Wait()
		if len(f.thresholds) != 2 || f.thresholds[0] != 3 || f.thresholds[1] != 3 {
			t.Fatalf("el ciclo mezcló umbrales: %v", f.thresholds)
		}

		time.Sleep(10 * time.Second)
		settings.set(Settings{Interval: 5 * time.Second, FailureThreshold: 2})
		synctest.Wait()
		if len(started) != 1 {
			t.Fatal("acortar el intervalo debe despertar la espera vencida")
		}
		<-started
		release <- struct{}{}
		<-started
		release <- struct{}{}
		synctest.Wait()
		if len(f.thresholds) != 4 || f.thresholds[2] != 2 || f.thresholds[3] != 2 {
			t.Fatalf("el nuevo ciclo no usó el umbral actualizado: %v", f.thresholds)
		}
		cancel()
		<-done
	})
}
