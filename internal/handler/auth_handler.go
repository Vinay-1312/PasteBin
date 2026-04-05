package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/snipshare/snipshare/internal/middleware"
	"github.com/snipshare/snipshare/internal/models"
	"github.com/snipshare/snipshare/internal/service"
	"github.com/snipshare/snipshare/pkg/response"
	"github.com/snipshare/snipshare/pkg/validator"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input service.RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	if err := validator.Validate(input); err != nil {
		response.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	user, err := h.authSvc.Register(r.Context(), input)
	if err != nil {
		switch err {
		case service.ErrUserAlreadyExists:
			response.Error(w, http.StatusConflict, "user_exists", "A user with this email already exists")
		default:
			response.Error(w, http.StatusInternalServerError, "server_error", "Failed to register user")
		}
		return
	}
	response.JSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	accessToken, refreshToken, err := h.authSvc.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var input struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	accessToken, err := h.authSvc.RefreshToken(r.Context(), input.RefreshToken)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid_token", "Invalid or expired refresh token")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"access_token": accessToken})
}

func (h *AuthHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())
	var input struct {
		Label string `json:"label" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	rawKey, err := h.authSvc.GenerateAPIKey(r.Context(), userID, input.Label)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to create API key")
		return
	}
	response.JSON(w, http.StatusCreated, map[string]string{"key": rawKey, "label": input.Label})
}

func (h *AuthHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())
	keys, err := h.authSvc.ListAPIKeys(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "server_error", "Failed to list API keys")
		return
	}
	if keys == nil {
		keys = []models.APIKey{}
	}
	response.JSON(w, http.StatusOK, keys)
}

func (h *AuthHandler) DeleteAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_id", "Invalid API key ID")
		return
	}
	if err := h.authSvc.DeleteAPIKey(r.Context(), userID, id); err != nil {
		response.Error(w, http.StatusNotFound, "not_found", "API key not found")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}
