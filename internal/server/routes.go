package server

import (
	"net/http"
	"slices"

	"github.com/simakhin-dev/personal-website/internal/config"
	"github.com/simakhin-dev/personal-website/internal/db/generated"
	"github.com/simakhin-dev/personal-website/internal/handlers"
	"github.com/simakhin-dev/personal-website/internal/middleware"
	"github.com/simakhin-dev/personal-website/internal/repository"
	"github.com/simakhin-dev/personal-website/internal/service"
)

func setupRoutes(queries *generated.Queries, adminCfg config.AdminConfig) http.Handler {
	mux := http.NewServeMux()

	mainHandler := handlers.NewMainHandler()
	mainHandler.RegisterRoutes(mux)

	projectRepo := repository.NewProjectRepository(queries)
	projectService := service.NewProjectService(projectRepo)
	projectHandler := handlers.NewProjectHandler(projectService)
	projectHandler.RegisterRoutes(mux, adminCfg)

	projectImageRepo := repository.NewProjectImagesRepository(queries)
	projectImageService := service.NewProjectImageService(projectImageRepo)
	projectImageHandler := handlers.NewProjectImageHandler(projectImageService)
	projectImageHandler.RegisterRoutes(mux, adminCfg)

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
