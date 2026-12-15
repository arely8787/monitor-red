package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/config"
	"monitor-red/backend/internal/devices"
	api "monitor-red/backend/internal/http"
	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/storage"
	"monitor-red/backend/internal/whatsapp"
	"monitor-red/internal/web"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
)

func main() {
	command := ""
	if len(os.Args) == 2 {
		command = os.Args[1]
	}
	if len(os.Args) > 1 && command != "migrate" && command != "bootstrap-admin" {
		log.Fatal("uso: app [migrate|bootstrap-admin]")
	}
	if err := run(command); err != nil {
		log.Fatal(err)
	}
}

func run(command string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if command == "migrate" {
		if err := storage.Migrate(ctx, cfg.DatabaseURL); err != nil {
			return errors.New("falló la ejecución de migraciones de PostgreSQL")
		}
		log.Println("migraciones al día")
		return nil
	}
	if command == "" {
		if err := cfg.LoadHTTP(); err != nil {
			return err
		}
	}
	enviador, aviso := whatsapp.Nuevo(cfg.WhatsApp)
	if command == "" && aviso != "" {
		log.Println(aviso)
	}
	pool, err := storage.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return errors.New("no se pudo conectar a PostgreSQL")
	}
	defer pool.Close()

	users := storage.NewUserStore(pool)
	if command == "bootstrap-admin" {
		return bootstrapAdmin(ctx, users)
	}

	options, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return errors.New("REDIS_URL no es válida")
	}
	options.DialTimeout = 2 * time.Second
	options.ReadTimeout = 2 * time.Second
	options.WriteTimeout = 2 * time.Second
	options.ContextTimeoutEnabled = true
	client := redis.NewClient(options)
	defer client.Close()
	if err := client.Ping(ctx).Err(); err != nil {
		return errors.New("no se pudo conectar a Redis")
	}
	authentication, err := api.NewAuthentication(users, auth.NewRedisSessions(client), cfg.SessionTTL, cfg.SecureCookie)
	if err != nil {
		return err
	}
	ping := func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return err
		}
		return client.Ping(ctx).Err()
	}
	cipher, err := devices.NewCredentialCipher(cfg.RESTCONFKey)
	if err != nil {
		return err
	}
	pgConfig := pool.Config().ConnConfig
	protectedHosts := []string{pgConfig.Host}
	for _, fallback := range pgConfig.Fallbacks {
		protectedHosts = append(protectedHosts, fallback.Host)
	}
	if host, _, err := net.SplitHostPort(options.Addr); err == nil {
		protectedHosts = append(protectedHosts, host)
	}
	policy, err := monitoring.NewPolicy(cfg.MonitorAllowedCIDRs, cfg.MonitorDeniedCIDRs, cfg.MonitorRESTCONFPorts, protectedHosts)
	if err != nil {
		return err
	}
	settings, err := storage.NewMonitorSettingsStore(ctx, pool)
	if err != nil {
		return err
	}
	deviceStore := storage.NewDeviceStore(pool, cipher)
	prober := monitoring.NewProber(policy, cipher, cfg.MonitorTimeout)
	connectivity := api.NewConnectivity(deviceStore, prober)
	app := api.New(deviceStore, cfg.AllowedOrigins, ping, authentication, connectivity, deviceStore, storage.NewAlertStore(pool), storage.NewTicketStore(pool), storage.NewDashboardStore(pool), storage.NewTopologyStore(pool), storage.NewNotificationStore(pool), storage.NewReportStore(pool), storage.NewAuditStore(pool), settings, storage.NewWhatsAppHistoryStore(pool))
	web.Register(app)
	stop, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()
	// La cola de envío de WhatsApp corre en cada réplica: FOR UPDATE SKIP
	// LOCKED reparte las filas y cada mensaje sale una sola vez.
	queue := storage.NewWhatsAppQueue(pool)
	sender := whatsapp.Worker{Cola: queue, Enviador: enviador}
	senderDone := make(chan struct{})
	go func() {
		defer close(senderDone)
		sender.Run(stop)
	}()
	defer func() {
		stopSignals()
		<-senderDone
	}()
	// La retención también corre en cada réplica; la base deja que solo una
	// limpie el historial cada día.
	cleaner := whatsapp.Limpiador{Historial: queue, RetencionDias: cfg.WhatsApp.RetencionDias}
	cleanerDone := make(chan struct{})
	go func() {
		defer close(cleanerDone)
		cleaner.Run(stop)
	}()
	defer func() {
		stopSignals()
		<-cleanerDone
	}()
	if cfg.MonitorEnabled {
		collector := monitoring.NewAvailabilityCollector(deviceStore, prober, cfg.MonitorDeviceIDs, settings, cfg.MonitorConcurrency)
		done := make(chan struct{})
		go func() {
			defer close(done)
			collector.Run(stop)
		}()
		defer func() {
			stopSignals()
			<-done
		}()
	}
	return app.Listen(":"+cfg.Port, fiber.ListenConfig{GracefulContext: stop, ShutdownTimeout: 5 * time.Second})
}

func bootstrapAdmin(ctx context.Context, users auth.Users) error {
	email, err := auth.Email(os.Getenv("BOOTSTRAP_ADMIN_EMAIL"))
	if err != nil {
		return errors.New("BOOTSTRAP_ADMIN_EMAIL requiere un correo válido")
	}
	name, err := auth.Name(os.Getenv("BOOTSTRAP_ADMIN_NAME"))
	if err != nil {
		return errors.New("BOOTSTRAP_ADMIN_NAME requiere un nombre válido")
	}
	password := os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")
	os.Unsetenv("BOOTSTRAP_ADMIN_PASSWORD")
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if _, err := users.Create(ctx, auth.User{Email: email, Name: name, Roles: []string{auth.Admin}}, hash, true); err != nil {
		if errors.Is(err, auth.ErrAdminExists) || errors.Is(err, auth.ErrDuplicateEmail) {
			return err
		}
		return errors.New("no se pudo crear el administrador inicial")
	}
	log.Println("administrador inicial creado")
	return nil
}
