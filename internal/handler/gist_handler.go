package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/snipshare/snipshare/internal/cache"
	"github.com/snipshare/snipshare/internal/middleware"
	"github.com/snipshare/snipshare/internal/repository"
	"github.com/snipshare/snipshare/internal/service"
	"github.com/snipshare/snipshare/pkg/response"
	"github.com/snipshare/snipshare/pkg/validator"
)

type GistHandler struct {
	gistSvc   *service.GistService
	gistCache *cache.GistCache
}

func NewGistHandler(gistSvc *service.GistService, gistCache *cache.GistCache) *GistHandler {
	return &GistHandler{gistSvc: gistSvc, gistCache: gistCache}
}

func (h *GistHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())
	var input service.CreateGistInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	if err := validator.Validate(input); err != nil {
		response.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	gist, err := h.gistSvc.CreateGist(r.Context(), userID, input)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to create gist")
		return
	}
	response.JSON(w, http.StatusCreated, gist)
}

func (h *GistHandler) ListPublic(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1)
	limit := queryInt(r, "limit", 20)
	if limit > 100 {
		limit = 100
	}
	gists, total, err := h.gistSvc.ListPublicGists(r.Context(), page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to list gists")
		return
	}
	response.JSONWithMeta(w, http.StatusOK, gists, response.Meta{Page: page, Limit: limit, Total: total})
}

func (h *GistHandler) GetByShortCode(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	if h.gistCache != nil {
		if cached, err := h.gistCache.GetGist(r.Context(), shortCode); err == nil {
			_, _ = h.gistCache.IncrementViewCount(r.Context(), cached.ID.String())
			response.JSON(w, http.StatusOK, cached)
			return
		}
	}

	gist, err := h.gistSvc.GetGist(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Gist not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get gist")
		return
	}

	if h.gistCache != nil {
		_ = h.gistCache.SetGist(r.Context(), shortCode, gist)
		_, _ = h.gistCache.IncrementViewCount(r.Context(), gist.ID.String())
	}

	response.JSON(w, http.StatusOK, gist)
}

func (h *GistHandler) GetRawFile(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	filename := chi.URLParam(r, "filename")
	content, err := h.gistSvc.GetRawContent(r.Context(), shortCode, filename)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "File not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get file content")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(content)) //nolint:errcheck
}

func (h *GistHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())
	shortCode := chi.URLParam(r, "shortCode")

	existing, err := h.gistSvc.GetGist(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Gist not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get gist")
		return
	}

	var input service.UpdateGistInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	if err := validator.Validate(input); err != nil {
		response.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	gist, err := h.gistSvc.UpdateGist(r.Context(), userID, existing.ID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "forbidden", "You do not own this gist")
		case errors.Is(err, repository.ErrNotFound):
			response.Error(w, http.StatusNotFound, "not_found", "Gist not found")
		default:
			response.Error(w, http.StatusInternalServerError, "server_error", "Failed to update gist")
		}
		return
	}
	response.JSON(w, http.StatusOK, gist)
}

func (h *GistHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())
	shortCode := chi.URLParam(r, "shortCode")

	existing, err := h.gistSvc.GetGist(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Gist not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get gist")
		return
	}

	if err := h.gistSvc.DeleteGist(r.Context(), userID, existing.ID); err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "forbidden", "You do not own this gist")
		default:
			response.Error(w, http.StatusInternalServerError, "server_error", "Failed to delete gist")
		}
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *GistHandler) Fork(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())
	shortCode := chi.URLParam(r, "shortCode")

	existing, err := h.gistSvc.GetGist(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Gist not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get gist")
		return
	}

	fork, err := h.gistSvc.ForkGist(r.Context(), userID, existing.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to fork gist")
		return
	}
	response.JSON(w, http.StatusCreated, fork)
}

func (h *GistHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	versions, err := h.gistSvc.ListGistVersions(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Gist not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to list versions")
		return
	}
	response.JSON(w, http.StatusOK, versions)
}

func (h *GistHandler) GetVersion(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	versionStr := chi.URLParam(r, "version")
	versionNum, err := strconv.Atoi(versionStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_version", "Invalid version number")
		return
	}
	version, err := h.gistSvc.GetGistVersion(r.Context(), shortCode, versionNum)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Version not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get version")
		return
	}
	response.JSON(w, http.StatusOK, version)
}

func queryInt(r *http.Request, key string, defaultVal int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return defaultVal
	}
	return n
}

