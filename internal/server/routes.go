package server

import (
	"net/http"
	"slices"

	"github.com/simakhin-dev/personal-website/internal/handlers"
	"github.com/simakhin-dev/personal-website/internal/middleware"
)

func setupRoutes() http.Handler {
	mux := http.NewServeMux()

	mainHandler := handlers.NewMainHandler()
	mainHandler.RegisterRoutes(mux)

	return join(
		mux,
		middleware.Recoverer,
		middleware.Logger,
	)
}

type mw func(http.Handler) http.Handler

func join(h http.Handler, mws ...mw) http.Handler {
	for _, mw := range slices.Backward(mws) {
		h = mw(h)
	}
	return h
}
