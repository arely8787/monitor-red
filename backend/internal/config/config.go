package config

import (
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/whatsapp"
)

type Config struct {
	Port                 string
	DatabaseURL          string
	RedisURL             string
	AllowedOrigins       string
	SessionTTL           time.Duration
	SecureCookie         bool
	RESTCONFKey          string
	MonitorAllowedCIDRs  string
	MonitorDeniedCIDRs   string
	MonitorRESTCONFPorts string
	MonitorTimeout       time.Duration
	MonitorEnabled       bool
	MonitorDeviceIDs     []int64
	MonitorConcurrency   int
	WhatsApp             whatsapp.Config
}

func Load() (Config, error) {
	cfg := Config{DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL"))}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL es obligatoria")
	}
	return cfg, nil
}

func (cfg *Config) LoadHTTP() error {
	cfg.Port = valueOrDefault("PORT", "8080")
	cfg.RedisURL = strings.TrimSpace(os.Getenv("REDIS_URL"))
	if cfg.RedisURL == "" {
		return errors.New("REDIS_URL es obligatoria para el servidor HTTP")
	}
	cfg.AllowedOrigins = valueOrDefault("CORS_ALLOW_ORIGINS", "http://localhost:3000")
	for _, value := range strings.Split(cfg.AllowedOrigins, ",") {
		origin := strings.TrimSpace(value)
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
			u.User != nil || u.Scheme+"://"+u.Host != origin || strings.ContainsAny(origin, "* \t\r\n") {
			return errors.New("CORS_ALLOW_ORIGINS requiere orígenes HTTP(S) exactos sin comodines")
		}
	}
	var err error
	cfg.SessionTTL, err = time.ParseDuration(valueOrDefault("SESSION_TTL", "8h"))
	if err != nil || cfg.SessionTTL < time.Second || cfg.SessionTTL > 7*24*time.Hour || cfg.SessionTTL%time.Second != 0 {
		return errors.New("SESSION_TTL debe estar entre 1s y 168h en segundos enteros")
	}
	cfg.SecureCookie, err = strconv.ParseBool(valueOrDefault("SESSION_COOKIE_SECURE", "true"))
	if err != nil {
		return errors.New("SESSION_COOKIE_SECURE debe ser true o false")
	}
	cfg.RESTCONFKey = strings.TrimSpace(os.Getenv("RESTCONF_ENCRYPTION_KEY"))
	cfg.MonitorAllowedCIDRs = strings.TrimSpace(os.Getenv("MONITOR_ALLOWED_CIDRS"))
	cfg.MonitorDeniedCIDRs = strings.TrimSpace(os.Getenv("MONITOR_DENIED_CIDRS"))
	cfg.MonitorRESTCONFPorts = valueOrDefault("MONITOR_RESTCONF_PORTS", "443")
	cfg.MonitorTimeout, err = time.ParseDuration(valueOrDefault("MONITOR_TIMEOUT", "5s"))
	if err != nil || cfg.MonitorTimeout < 100*time.Millisecond || cfg.MonitorTimeout > 30*time.Second {
		return errors.New("MONITOR_TIMEOUT debe estar entre 100ms y 30s")
	}
	if cfg.WhatsApp, err = loadWhatsApp(); err != nil {
		return err
	}

	cfg.MonitorEnabled, err = strconv.ParseBool(valueOrDefault("MONITOR_ENABLED", "false"))
	if err != nil {
		return errors.New("MONITOR_ENABLED debe ser true o false")
	}
	if !cfg.MonitorEnabled {
		return nil
	}
	if cfg.MonitorAllowedCIDRs == "" {
		return errors.New("MONITOR_ALLOWED_CIDRS es obligatoria para monitoreo periódico")
	}
	cfg.MonitorConcurrency, err = strconv.Atoi(valueOrDefault("MONITOR_CONCURRENCY", "2"))
	if err != nil || cfg.MonitorConcurrency < 1 || cfg.MonitorConcurrency > 4 {
		return errors.New("MONITOR_CONCURRENCY debe estar entre 1 y 4")
	}
	cfg.MonitorDeviceIDs = nil
	seen := make(map[int64]bool)
	for _, value := range strings.Split(os.Getenv("MONITOR_DEVICE_IDS"), ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil || id < 1 {
			return errors.New("MONITOR_DEVICE_IDS requiere IDs positivos separados por comas")
		}
		if !seen[id] {
			cfg.MonitorDeviceIDs = append(cfg.MonitorDeviceIDs, id)
			seen[id] = true
		}
	}

	return nil
}

// loadWhatsApp rechaza valores mal escritos, pero no exige las credenciales de
// Meta: si faltan, whatsapp.Nuevo avisa al arrancar y la app sigue en pie.
func loadWhatsApp() (whatsapp.Config, error) {
	c := whatsapp.Config{
		Proveedor:     strings.ToLower(valueOrDefault("WHATSAPP_PROVEEDOR", whatsapp.ProveedorLog)),
		Token:         strings.TrimSpace(os.Getenv("WHATSAPP_TOKEN")),
		PhoneNumberID: strings.TrimSpace(os.Getenv("WHATSAPP_PHONE_NUMBER_ID")),
		Plantilla:     strings.TrimSpace(os.Getenv("WHATSAPP_PLANTILLA")),
		Idioma:        valueOrDefault("WHATSAPP_IDIOMA", whatsapp.IdiomaPredeterminado),
		APIVersion:    strings.TrimSpace(os.Getenv("WHATSAPP_API_VERSION")),
	}
	if c.Proveedor != whatsapp.ProveedorLog && c.Proveedor != whatsapp.ProveedorMeta {
		return c, errors.New("WHATSAPP_PROVEEDOR debe ser log o meta")
	}
	days, err := strconv.Atoi(valueOrDefault("WHATSAPP_RETENCION_DIAS", strconv.Itoa(whatsapp.RetencionDiasPredeterminada)))
	if err != nil || days < whatsapp.RetencionDiasMinima || days > whatsapp.RetencionDiasMaxima {
		return c, errors.New("WHATSAPP_RETENCION_DIAS debe estar entre 1 y 365")
	}
	c.RetencionDias = days
	return c, nil
}

func valueOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func ResolveMonitorSettings(overrides monitoring.SettingsPatch) (monitoring.Settings, error) {
	var settings monitoring.Settings
	if overrides.Interval != nil {
		settings.Interval = *overrides.Interval
	} else {
		interval, err := monitoring.ParseInterval(valueOrDefault("MONITOR_INTERVAL", monitoring.DefaultInterval.String()))
		if err != nil {
			return settings, errors.New("MONITOR_INTERVAL debe estar entre 1s y 24h")
		}
		settings.Interval = interval
	}
	if overrides.FailureThreshold != nil {
		settings.FailureThreshold = *overrides.FailureThreshold
	} else {
		threshold, err := strconv.Atoi(valueOrDefault("MONITOR_ALERT_FAILURE_THRESHOLD", strconv.Itoa(monitoring.DefaultFailureThreshold)))
		if err != nil || monitoring.ValidateFailureThreshold(threshold) != nil {
			return settings, errors.New("MONITOR_ALERT_FAILURE_THRESHOLD debe estar entre 2 y 100")
		}
		settings.FailureThreshold = threshold
	}
	return settings, nil
}
