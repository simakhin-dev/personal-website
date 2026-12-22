package handlers

import (
	"net/http"

	"github.com/simakhin-dev/personal-website/internal/config"
	"github.com/simakhin-dev/personal-website/internal/middleware"
	"github.com/simakhin-dev/personal-website/internal/service"
	"github.com/simakhin-dev/personal-website/pkg/httpx"
	"github.com/simakhin-dev/personal-website/pkg/response"
)

type ProjectImageHandler struct {
	service *service.ProjectImageService
}

type createProjectImageRequest struct {
	URL       string `json:"url" validate:"required"`
	Alt       string `json:"alt" validate:"required,max=255"`
	SortOrder int    `json:"sort_order" validate:"gte=0"`
}

func NewProjectImageHandler(projectImageService *service.ProjectImageService) *ProjectImageHandler {
	return &ProjectImageHandler{service: projectImageService}
}

func (h *ProjectImageHandler) RegisterRoutes(mux *http.ServeMux, adminCfg config.AdminConfig) {
	mux.Handle(
		"POST /projects/{projectID}/images",
		middleware.Auth(httpx.JSONBody[createProjectImageRequest](h.create), adminCfg),
	)
	mux.HandleFunc("GET /projects/{projectID}/images", h.getAll)
	mux.HandleFunc("GET /projects/{projectID}/images/{imageID}", h.getByID)
	mux.Handle(
		"DELETE /projects/{projectID}/images/{imageID}",
		middleware.Auth(http.HandlerFunc(h.deleteByID), adminCfg),
	)
}

func (h *ProjectImageHandler) create(w http.ResponseWriter, r *http.Request, req createProjectImageRequest) {
	projectID, err := parseUUID(r.PathValue("projectID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	image, err := h.service.Create(r.Context(), service.CreateProjectImageDTO{
		ProjectID: projectID,
		URL:       req.URL,
		Alt:       req.Alt,
		SortOrder: req.SortOrder,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create project image")
		return
	}

	response.JSON(w, http.StatusCreated, response.Response{
		Message: "created successfully",
		Data:    response.Data{"image": image},
	})
}

func (h *ProjectImageHandler) getAll(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUID(r.PathValue("projectID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	images, err := h.service.GetAll(r.Context(), projectID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to get project images")
		return
	}

	response.JSON(w, http.StatusOK, response.Response{
		Message: "get successfully",
		Data:    response.Data{"images": images},
	})
}

func (h *ProjectImageHandler) getByID(w http.ResponseWriter, r *http.Request) {
	imageID, err := parseUUID(r.PathValue("imageID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid image id")
		return
	}

	image, err := h.service.GetByID(r.Context(), imageID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "project image not found")
		return
	}

	response.JSON(w, http.StatusOK, response.Response{
		Message: "get successfully",
		Data:    response.Data{"image": image},
	})
}

func (h *ProjectImageHandler) deleteByID(w http.ResponseWriter, r *http.Request) {
	imageID, err := parseUUID(r.PathValue("imageID"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid image id")
		return
	}

	if err := h.service.DeleteByID(r.Context(), imageID); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to delete project image")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
