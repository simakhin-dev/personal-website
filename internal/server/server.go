package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/simakhin-dev/personal-website/internal/config"
	"github.com/simakhin-dev/personal-website/internal/db/generated"
)

type Server struct {
	cfg    *config.Config
	server *http.Server
}

func New(cfg *config.Config, queries *generated.Queries) *Server {
	return &Server{
		cfg: cfg,
		server: &http.Server{
			Addr:         ":" + cfg.HTTP.Port,
			Handler:      setupRoutes(queries, cfg.Admin),
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

func (s *Server) Start(ctx context.Context) error {
	quit := make(chan error, 1)
	go func() {
		slog.Info("server is listening", slog.String("port", s.cfg.HTTP.Port))

		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			quit <- err
		}
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutting down...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.HTTP.ShutdownTimeout)
		defer cancel()

		return s.server.Shutdown(shutdownCtx)
	case err := <-quit:
		return err
	}
}
