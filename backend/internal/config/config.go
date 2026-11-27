package config

import (
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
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

	return nil
}

func valueOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
