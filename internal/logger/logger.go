package logger

import (
	"log/slog"
	"os"

	"github.com/simakhin-dev/personal-website/internal/config"
)

func New(env config.EnvMode) (*slog.Logger, error) {
	var handler slog.Handler

	switch env {
	case config.EnvModeProduction:
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})

	case config.EnvModeDevelopment:
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level:     slog.LevelDebug,
			AddSource: true,
		})
	}

	return slog.New(handler), nil
}
