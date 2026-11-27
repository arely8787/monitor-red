package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"monitor-red/backend/internal/config"
	api "monitor-red/backend/internal/http"
	"monitor-red/backend/internal/storage"
)

func main() {
	migrateOnly := len(os.Args) == 2 && os.Args[1] == "migrate"
	if len(os.Args) > 1 && !migrateOnly {
		log.Fatal("uso: app [migrate]")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if migrateOnly {
		if err := storage.Migrate(ctx, cfg.DatabaseURL); err != nil {
			log.Fatalf("aplicar migraciones: %v", err)
		}
		log.Println("migraciones aplicadas")
		return
	}

	pool, err := storage.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("conectar a PostgreSQL: %v", err)
	}
	defer pool.Close()

	app := api.New(storage.NewDeviceStore(pool), cfg.AllowedOrigins, pool.Ping)
	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("servidor detenido: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	if err := app.Shutdown(); err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("cerrar servidor: %v", err)
	}
}
