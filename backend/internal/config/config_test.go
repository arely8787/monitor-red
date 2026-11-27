package config

import "testing"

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
	t.Setenv("REDIS_URL", "redis://redis:6379/0")
	t.Setenv("MONITOR_ENABLED", "true")
	t.Setenv("MONITOR_ALLOWED_CIDRS", "192.0.2.0/24")
	t.Setenv("MONITOR_DEVICE_IDS", "1")
	t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", "")
	var cfg Config
	if err := cfg.LoadHTTP(); err != nil || cfg.MonitorAlertFailureThreshold != 3 {
		t.Fatalf("unexpected threshold: %d, %v", cfg.MonitorAlertFailureThreshold, err)
	}
	for _, invalid := range []string{"1", "101", "invalid"} {
		t.Setenv("MONITOR_ALERT_FAILURE_THRESHOLD", invalid)
		if err := cfg.LoadHTTP(); err == nil {
			t.Errorf("accepted invalid threshold %s", invalid)
		}
	}
}
