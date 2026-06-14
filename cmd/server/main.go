package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/your-org/gps-platform/internal/config"
	"github.com/your-org/gps-platform/internal/health"
	"github.com/your-org/gps-platform/internal/server"
)

func main() {

	cfg, err := config.Load(
		"configs/config.yaml",
	)
	if err != nil {
		log.Fatal(err)
	}

	health.Start(
		cfg.Health.Port,
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	defer cancel()

	srv := server.New(cfg)

	go func() {

		sig := make(
			chan os.Signal,
			1,
		)

		signal.Notify(
			sig,
			syscall.SIGINT,
			syscall.SIGTERM,
		)

		<-sig

		cancel()
	}()

	if err := srv.Start(ctx); err != nil {
		log.Fatal(err)
	}
}
