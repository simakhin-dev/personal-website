package main

import (
	"context"
	"log"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/simakhin-dev/personal-website/internal/config"
	"github.com/simakhin-dev/personal-website/internal/db"
	"github.com/simakhin-dev/personal-website/internal/db/generated"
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

	pgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pgPool, err := db.NewPostgresPool(pgCtx, cfg.Postgres)
	if err != nil {
		slog.Error("failed to connect to postgres", slog.Any("error", err))
		return
	}
	defer pgPool.Close()
	queries := generated.New(pgPool)
	slog.Info("connected to postgres successfully!")

	slog.Debug("running...", slog.Any("env", cfg.Env))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	s := server.New(cfg, queries)
	if err := s.Start(ctx); err != nil {
		slog.Error("an error occurred when starting server", slog.Any("error", err))
		return
	}
}
