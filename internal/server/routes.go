package server

import (
	"net/http"

	"github.com/simakhin-dev/personal-website/internal/handlers"
)

func setupRoutes() http.Handler {
	mux := http.NewServeMux()

	mainHandler := handlers.NewMainHandler()
	mainHandler.RegisterRoutes(mux)

	return mux
}
