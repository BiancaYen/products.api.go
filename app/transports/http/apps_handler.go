package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"hyve-apps/app/service/apps"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type AppsHandler struct {
	appsService apps.Service
}

func NewAppsHandler(appsService apps.Service) *AppsHandler {
	return &AppsHandler{
		appsService: appsService,
	}
}

func (h *AppsHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1/apps", func(r chi.Router) {
		r.Get("/", h.ListApps)
		r.Post("/", h.CreateApp)
		r.Get("/{id}", h.GetApp)
		r.Put("/{id}", h.UpdateApp)
		r.Delete("/{id}", h.DeleteApp)
	})
}

func (h *AppsHandler) ListApps(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	apps, err := h.appsService.ListApps(ctx)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": err.Error()})
		return
	}

	render.JSON(w, r, apps)
}

func (h *AppsHandler) CreateApp(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req apps.CreateAppRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid request body"})
		return
	}

	// Basic validation
	if req.Name == "" || req.Domain == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Name and domain are required"})
		return
	}

	app, err := h.appsService.CreateApp(ctx, &req)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": err.Error()})
		return
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, app)
}

func (h *AppsHandler) GetApp(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid app ID"})
		return
	}

	app, err := h.appsService.GetApp(ctx, id)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": err.Error()})
		return
	}

	if app == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, map[string]string{"error": "App not found"})
		return
	}

	render.JSON(w, r, app)
}

func (h *AppsHandler) UpdateApp(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid app ID"})
		return
	}

	var req apps.UpdateAppRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid request body"})
		return
	}

	// Basic validation
	if req.Name == "" || req.Domain == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Name and domain are required"})
		return
	}

	app, err := h.appsService.UpdateApp(ctx, id, &req)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": err.Error()})
		return
	}

	render.JSON(w, r, app)
}

func (h *AppsHandler) DeleteApp(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid app ID"})
		return
	}

	if err := h.appsService.DeleteApp(ctx, id); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": err.Error()})
		return
	}

	render.Status(r, http.StatusNoContent)
}
