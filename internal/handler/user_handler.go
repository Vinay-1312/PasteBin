package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/snipshare/snipshare/internal/middleware"
	"github.com/snipshare/snipshare/internal/repository"
	"github.com/snipshare/snipshare/internal/service"
	"github.com/snipshare/snipshare/pkg/response"
)

type UserHandler struct {
	userRepo *repository.UserRepo
	gistSvc  *service.GistService
}

func NewUserHandler(userRepo *repository.UserRepo, gistSvc *service.GistService) *UserHandler {
	return &UserHandler{userRepo: userRepo, gistSvc: gistSvc}
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := h.userRepo.GetByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get user")
		return
	}
	response.JSON(w, http.StatusOK, user)
}

func (h *UserHandler) ListUserGists(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := h.userRepo.GetByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get user")
		return
	}

	page := queryInt(r, "page", 1)
	limit := queryInt(r, "limit", 20)
	gists, total, err := h.gistSvc.ListUserGists(r.Context(), user.ID, page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to list gists")
		return
	}
	response.JSONWithMeta(w, http.StatusOK, gists, response.Meta{Page: page, Limit: limit, Total: total})
}

func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}
	user, err := h.userRepo.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get user")
		return
	}
	response.JSON(w, http.StatusOK, user)
}

func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}
	var input struct {
		Username  string  `json:"username"`
		AvatarURL *string `json:"avatar_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	user, err := h.userRepo.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to get user")
		return
	}
	if input.Username != "" {
		user.Username = input.Username
	}
	if input.AvatarURL != nil {
		user.AvatarURL = input.AvatarURL
	}
	if err := h.userRepo.Update(r.Context(), user); err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to update user")
		return
	}
	response.JSON(w, http.StatusOK, user)
}
