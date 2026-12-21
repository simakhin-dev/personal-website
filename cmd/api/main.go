package main

import (
	"context"
	"log"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/simakhin-dev/personal-website/internal/config"
	"github.com/simakhin-dev/personal-website/internal/logger"
	"github.com/simakhin-dev/personal-website/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	l, err := logger.New(cfg.Env)
	if err != nil {
		log.Fatal(err)
	}
	slog.SetDefault(l)

	slog.Debug("running...", slog.Any("env", cfg.Env))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	s := server.New(cfg)
	if err := s.Start(ctx); err != nil {
		slog.Error("an error occurred when starting server", slog.Any("error", err))
		return
	}
}
