package handlers

import (
	"net/http"

	"github.com/simakhin-dev/personal-website/pkg/response"
)

type MainHandler struct{}

func NewMainHandler() *MainHandler {
	return &MainHandler{}
}

func (h *MainHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.healthCheck)
}

func (h *MainHandler) healthCheck(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, "server is healthy!")
}
