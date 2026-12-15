package monitoring

import (
	"errors"
	"time"
)

const (
	DefaultInterval         = time.Minute
	DefaultFailureThreshold = 3
)

type Settings struct {
	Interval         time.Duration
	FailureThreshold int
}

// SettingsPatch also represents the optional overrides persisted in PostgreSQL.
// Thresholds no son sobrescrituras: sus columnas siempre tienen valor.
type SettingsPatch struct {
	Interval         *time.Duration
	FailureThreshold *int
	Thresholds       AlertThresholdsPatch
}

func ParseInterval(value string) (time.Duration, error) {
	interval, err := time.ParseDuration(value)
	if err != nil || interval < time.Second || interval > 24*time.Hour {
		return 0, errors.New("el intervalo de monitoreo debe estar entre 1s y 24h")
	}
	return interval, nil
}

func ValidateFailureThreshold(value int) error {
	if value < 2 || value > 100 {
		return errors.New("el umbral de fallos debe estar entre 2 y 100")
	}
	return nil
}

// SettingsSource returns a consistent snapshot and a channel closed when it changes.
type SettingsSource interface {
	Snapshot() (Settings, <-chan struct{})
}
