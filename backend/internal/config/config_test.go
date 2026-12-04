package config

import (
	"testing"
	"time"

	"monitor-red/backend/internal/monitoring"
)

func TestPeriodicMonitoringRequiresOptIn(t *testing.T) {
	t.Setenv("REDIS_URL", "redis://redis:6379/0")
	t.Setenv("MONITOR_ENABLED", "")
	t.Setenv("MONITOR_ALLOWED_CIDRS", "192.0.2.0/24")
	t.Setenv("MONITOR_DEVICE_IDS", "5,6,5")
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "3")
	var cfg Config
	if err := cfg.LoadHTTP(); err != nil || cfg.MonitorEnabled || len(cfg.MonitorDeviceIDs) != 0 {
		t.Fatalf("unexpected default: enabled=%v, err=%v", cfg.MonitorEnabled, err)
	}
	t.Setenv("MONITOR_ENABLED", "true")
	if err := cfg.LoadHTTP(); err != nil || !cfg.MonitorEnabled || len(cfg.MonitorDeviceIDs) != 2 {
		t.Fatalf("unexpected opt-in: enabled=%v, err=%v", cfg.MonitorEnabled, err)
	}
	t.Setenv("MONITOR_DEVICE_IDS", "")
	if err := cfg.LoadHTTP(); err == nil {
		t.Fatal("enabled monitoring without authorized devices")
	}
}

func TestAvailabilityAlertThreshold(t *testing.T) {
	t.Setenv("MONITOR_INTERVAL", "")
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "")
	settings, err := ResolveMonitorSettings(monitoring.SettingsPatch{})
	if err != nil || settings != (monitoring.Settings{Interval: time.Minute, FailureThreshold: 3}) {
		t.Fatalf("valores predeterminados inesperados: %+v, %v", settings, err)
	}
	for _, invalid := range []string{"1", "101", "invalid"} {
		t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", invalid)
		if _, err := ResolveMonitorSettings(monitoring.SettingsPatch{}); err == nil {
			t.Errorf("aceptó un umbral inválido: %s", invalid)
		}
	}
	t.Setenv("MONITOR_INTERVAL", "1.5s")
	settings, err = ResolveMonitorSettings(monitoring.SettingsPatch{FailureThreshold: new(4)})
	if err != nil || settings.Interval != 1500*time.Millisecond || settings.FailureThreshold != 4 {
		t.Fatalf("precedencia inesperada: %+v, %v", settings, err)
	}
	t.Setenv("MONITOR_INTERVAL", "inválido")
	interval := 90 * time.Second
	settings, err = ResolveMonitorSettings(monitoring.SettingsPatch{Interval: &interval, FailureThreshold: new(4)})
	if err != nil || settings.Interval != interval || settings.FailureThreshold != 4 {
		t.Fatalf("los valores persistidos deben prevalecer: %+v, %v", settings, err)
	}
}
