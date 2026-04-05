package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/snipshare/snipshare/internal/config"
	"github.com/snipshare/snipshare/internal/hasher"
	"github.com/snipshare/snipshare/internal/models"
	"github.com/snipshare/snipshare/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrExpiredAPIKey      = errors.New("api key expired")
)

type RegisterInput struct {
	Username string `json:"username" validate:"required,min=3,max=50,alphanum"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type AuthService struct {
	userRepo   *repository.UserRepo
	apiKeyRepo *repository.APIKeyRepo
	cfg        config.JWTConfig
}

func NewAuthService(userRepo *repository.UserRepo, apiKeyRepo *repository.APIKeyRepo, cfg config.JWTConfig) *AuthService {
	return &AuthService{userRepo: userRepo, apiKeyRepo: apiKeyRepo, cfg: cfg}
}

func (s *AuthService) Register(ctx context.Context, input RegisterInput) (*models.User, error) {
	_, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err == nil {
		return nil, ErrUserAlreadyExists
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		ID:           uuid.New(),
		Username:     input.Username,
		Email:        input.Email,
		PasswordHash: string(hash),
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (accessToken, refreshToken string, err error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return "", "", ErrInvalidCredentials
	}
	if err != nil {
		return "", "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", ErrInvalidCredentials
	}

	accessToken, err = s.generateJWT(user.ID.String(), "access", s.cfg.AccessTokenTTL)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = s.generateJWT(user.ID.String(), "refresh", s.cfg.RefreshTokenTTL)
	return
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, error) {
	claims, err := s.parseJWT(refreshToken)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	if claims["type"] != "refresh" {
		return "", ErrInvalidCredentials
	}
	userID, ok := claims["sub"].(string)
	if !ok {
		return "", ErrInvalidCredentials
	}
	return s.generateJWT(userID, "access", s.cfg.AccessTokenTTL)
}

func (s *AuthService) ValidateAccessToken(tokenStr string) (uuid.UUID, error) {
	claims, err := s.parseJWT(tokenStr)
	if err != nil {
		return uuid.Nil, ErrInvalidCredentials
	}
	if claims["type"] != "access" {
		return uuid.Nil, ErrInvalidCredentials
	}
	sub, ok := claims["sub"].(string)
	if !ok {
		return uuid.Nil, ErrInvalidCredentials
	}
	return uuid.Parse(sub)
}

func (s *AuthService) GenerateAPIKey(ctx context.Context, userID uuid.UUID, label string) (string, error) {
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}
	rawKey := base64.URLEncoding.EncodeToString(rawBytes)
	keyHash := hasher.HashContent(rawKey)

	apiKey := &models.APIKey{
		ID:      uuid.New(),
		UserID:  userID,
		KeyHash: keyHash,
		Label:   label,
	}
	if err := s.apiKeyRepo.Create(ctx, apiKey); err != nil {
		return "", fmt.Errorf("store api key: %w", err)
	}
	return rawKey, nil
}

func (s *AuthService) ListAPIKeys(ctx context.Context, userID uuid.UUID) ([]models.APIKey, error) {
	return s.apiKeyRepo.ListByUser(ctx, userID)
}

func (s *AuthService) DeleteAPIKey(ctx context.Context, userID, keyID uuid.UUID) error {
	return s.apiKeyRepo.DeleteForUser(ctx, keyID, userID)
}

func (s *AuthService) ValidateAPIKey(ctx context.Context, rawKey string) (*models.User, error) {
	keyHash := hasher.HashContent(rawKey)
	apiKey, err := s.apiKeyRepo.GetByKeyHash(ctx, keyHash)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if apiKey.ExpiresAt != nil && apiKey.ExpiresAt.Before(time.Now()) {
		return nil, ErrExpiredAPIKey
	}
	go s.apiKeyRepo.UpdateLastUsed(context.Background(), apiKey.ID) //nolint:errcheck
	return s.userRepo.GetByID(ctx, apiKey.UserID)
}

func (s *AuthService) generateJWT(userID, tokenType string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub":  userID,
		"type": tokenType,
		"exp":  time.Now().Add(ttl).Unix(),
		"iat":  time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.Secret))
}

func (s *AuthService) parseJWT(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.Secret), nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidCredentials
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidCredentials
	}
	return claims, nil
}
