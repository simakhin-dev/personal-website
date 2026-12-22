package handlers

import (
	"net/http"

	"github.com/simakhin-dev/personal-website/internal/config"
	"github.com/simakhin-dev/personal-website/internal/middleware"
	"github.com/simakhin-dev/personal-website/internal/service"
	"github.com/simakhin-dev/personal-website/pkg/httpx"
	"github.com/simakhin-dev/personal-website/pkg/response"
)

type createProjectReq struct {
	Title        string   `json:"title" validate:"required,max=255"`
	Description  string   `json:"description" validate:"required"`
	Stack        []string `json:"stack" validate:"required,min=1"`
	MainImageURL string   `json:"main_image_url" validate:"required"`
	URL          string   `json:"url" validate:"omitempty,url"`
	SourceURL    string   `json:"source_url" validate:"omitempty,url"`
	IsFeatured   bool     `json:"is_featured"`
	IsPersonal   bool     `json:"is_personal"`
	SortOrder    int      `json:"sort_order" validate:"gte=0"`
}

type ProjectHandler struct {
	svc *service.ProjectService
}

func NewProjectHandler(svc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		svc: svc,
	}
}

func (h *ProjectHandler) RegisterRoutes(mux *http.ServeMux, adminCfg config.AdminConfig) {
	mux.Handle(
		"POST /projects",
		middleware.Auth(httpx.JSONBody[createProjectReq](h.create), adminCfg),
	)
	mux.HandleFunc("GET /projects", h.getAll)
	mux.HandleFunc("GET /projects/{id}", h.getByID)
	mux.Handle(
		"DELETE /projects/{id}",
		middleware.Auth(http.HandlerFunc(h.deleteByID), adminCfg),
	)
}

func (h *ProjectHandler) create(w http.ResponseWriter, r *http.Request, req createProjectReq) {
	project, err := h.svc.Create(r.Context(), service.CreateProjectDTO{
		Title:        req.Title,
		Description:  req.Description,
		Stack:        req.Stack,
		MainImageURL: req.MainImageURL,
		URL:          req.URL,
		SourceURL:    req.SourceURL,
		IsFeatured:   req.IsFeatured,
		IsPersonal:   req.IsPersonal,
		SortOrder:    req.SortOrder,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create project")
		return
	}

	response.JSON(w, http.StatusCreated, response.Response{
		Message: "created successfully",
		Data:    response.Data{"project": project},
	})
}

func (h *ProjectHandler) getAll(w http.ResponseWriter, r *http.Request) {
	projects, err := h.svc.GetAll(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to get projects")
		return
	}

	response.JSON(w, http.StatusOK, response.Response{
		Message: "get successfully",
		Data: response.Data{
			"projects": projects,
		},
	})
}

func (h *ProjectHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	project, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "project not found")
		return
	}

	response.JSON(w, http.StatusOK, response.Response{
		Message: "get successfully",
		Data:    response.Data{"project": project},
	})
}

func (h *ProjectHandler) deleteByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	if err := h.svc.DeleteByID(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to delete project")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
