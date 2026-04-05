package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/snipshare/snipshare/internal/hasher"
	"github.com/snipshare/snipshare/internal/models"
	"github.com/snipshare/snipshare/internal/queue"
	"github.com/snipshare/snipshare/internal/repository"
)

var ErrForbidden = errors.New("forbidden")

const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

type GistFileInput struct {
	Filename string `json:"filename" validate:"required"`
	Language string `json:"language"`
	Content  string `json:"content" validate:"required"`
}

type CreateGistInput struct {
	Title         string          `json:"title" validate:"required,max=500"`
	Description   string          `json:"description"`
	IsPublic      bool            `json:"is_public"`
	Files         []GistFileInput `json:"files" validate:"required,min=1"`
	CommitMessage string          `json:"commit_message"`
}

type UpdateGistInput struct {
	Title         string          `json:"title" validate:"required,max=500"`
	Description   string          `json:"description"`
	IsPublic      bool            `json:"is_public"`
	Files         []GistFileInput `json:"files" validate:"required,min=1"`
	CommitMessage string          `json:"commit_message"`
}

type GistService struct {
	db              *pgxpool.Pool
	gistRepo        *repository.GistRepo
	gistFileRepo    *repository.GistFileRepo
	gistVersionRepo *repository.GistVersionRepo
	contentRepo     *repository.ContentRepo
	userRepo        *repository.UserRepo
	publisher       *queue.Publisher
}

func NewGistService(
	db *pgxpool.Pool,
	gistRepo *repository.GistRepo,
	gistFileRepo *repository.GistFileRepo,
	gistVersionRepo *repository.GistVersionRepo,
	contentRepo *repository.ContentRepo,
	userRepo *repository.UserRepo,
	publisher *queue.Publisher,
) *GistService {
	return &GistService{
		db:              db,
		gistRepo:        gistRepo,
		gistFileRepo:    gistFileRepo,
		gistVersionRepo: gistVersionRepo,
		contentRepo:     contentRepo,
		userRepo:        userRepo,
		publisher:       publisher,
	}
}

func (s *GistService) CreateGist(ctx context.Context, userID uuid.UUID, input CreateGistInput) (*models.Gist, error) {
	shortCode, err := generateShortCode(8)
	if err != nil {
		return nil, fmt.Errorf("generate short code: %w", err)
	}

	desc := &input.Description
	if input.Description == "" {
		desc = nil
	}

	gist := &models.Gist{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       input.Title,
		Description: desc,
		IsPublic:    input.IsPublic,
		ShortCode:   shortCode,
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := s.gistRepo.Create(ctx, gist); err != nil {
		return nil, fmt.Errorf("create gist: %w", err)
	}

	var fileIDs []string
	var files []models.GistFile
	for i, f := range input.Files {
		hash := hasher.HashContent(f.Content)
		if err := s.contentRepo.Upsert(ctx, hash, f.Content); err != nil {
			return nil, fmt.Errorf("upsert content: %w", err)
		}
		gf := models.GistFile{
			ID:           uuid.New(),
			GistID:       gist.ID,
			Filename:     f.Filename,
			Language:     f.Language,
			ContentHash:  hash,
			DisplayOrder: i,
		}
		files = append(files, gf)
		fileIDs = append(fileIDs, gf.ID.String())
	}

	if err := s.gistFileRepo.CreateBatch(ctx, files); err != nil {
		return nil, fmt.Errorf("create gist files: %w", err)
	}

	// Use first file's hash for version tracking
	versionHash := files[0].ContentHash
	cm := input.CommitMessage
	version := &models.GistVersion{
		ID:            uuid.New(),
		GistID:        gist.ID,
		VersionNumber: 1,
		ContentHash:   versionHash,
		CommitMessage: nilIfEmpty(cm),
	}
	if err := s.gistVersionRepo.Create(ctx, version); err != nil {
		return nil, fmt.Errorf("create version: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	s.publishEvent("gist.created", gist.ID.String(), fileIDs)
	return gist, nil
}

func (s *GistService) UpdateGist(ctx context.Context, userID uuid.UUID, gistID uuid.UUID, input UpdateGistInput) (*models.Gist, error) {
	gist, err := s.gistRepo.GetByID(ctx, gistID)
	if err != nil {
		return nil, err
	}
	if gist.UserID != userID {
		return nil, ErrForbidden
	}

	oldFiles, err := s.gistFileRepo.GetByGistID(ctx, gistID)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Decrement old content ref counts
	for _, f := range oldFiles {
		if err := s.contentRepo.DecrementRefCount(ctx, f.ContentHash); err != nil {
			return nil, err
		}
	}

	// Delete old files
	if err := s.gistFileRepo.DeleteByGistID(ctx, gistID); err != nil {
		return nil, err
	}

	desc := nilIfEmpty(input.Description)
	gist.Title = input.Title
	gist.Description = desc
	gist.IsPublic = input.IsPublic
	if err := s.gistRepo.Update(ctx, gist); err != nil {
		return nil, err
	}

	var fileIDs []string
	var newFiles []models.GistFile
	for i, f := range input.Files {
		hash := hasher.HashContent(f.Content)
		if err := s.contentRepo.Upsert(ctx, hash, f.Content); err != nil {
			return nil, err
		}
		gf := models.GistFile{
			ID:           uuid.New(),
			GistID:       gistID,
			Filename:     f.Filename,
			Language:     f.Language,
			ContentHash:  hash,
			DisplayOrder: i,
		}
		newFiles = append(newFiles, gf)
		fileIDs = append(fileIDs, gf.ID.String())
	}

	if err := s.gistFileRepo.CreateBatch(ctx, newFiles); err != nil {
		return nil, err
	}

	latest, _ := s.gistVersionRepo.GetLatestVersion(ctx, gistID)
	nextVersion := 1
	if latest != nil {
		nextVersion = latest.VersionNumber + 1
	}
	version := &models.GistVersion{
		ID:            uuid.New(),
		GistID:        gistID,
		VersionNumber: nextVersion,
		ContentHash:   newFiles[0].ContentHash,
		CommitMessage: nilIfEmpty(input.CommitMessage),
	}
	if err := s.gistVersionRepo.Create(ctx, version); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	s.publishEvent("gist.updated", gistID.String(), fileIDs)
	return gist, nil
}

func (s *GistService) DeleteGist(ctx context.Context, userID uuid.UUID, gistID uuid.UUID) error {
	gist, err := s.gistRepo.GetByID(ctx, gistID)
	if err != nil {
		return err
	}
	if gist.UserID != userID {
		return ErrForbidden
	}

	files, err := s.gistFileRepo.GetByGistID(ctx, gistID)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for _, f := range files {
		if err := s.contentRepo.DecrementRefCount(ctx, f.ContentHash); err != nil {
			return err
		}
	}

	if err := s.gistRepo.Delete(ctx, gistID); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	s.publishEvent("gist.deleted", gistID.String(), nil)
	return nil
}

func (s *GistService) GetGist(ctx context.Context, shortCode string) (*models.GistWithFiles, error) {
	gist, err := s.gistRepo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	files, err := s.gistFileRepo.GetByGistID(ctx, gist.ID)
	if err != nil {
		return nil, err
	}
	author, _ := s.userRepo.GetByID(ctx, gist.UserID)
	return &models.GistWithFiles{Gist: *gist, Files: files, Author: author}, nil
}

func (s *GistService) ListUserGists(ctx context.Context, userID uuid.UUID, page, limit int) ([]models.Gist, int, error) {
	return s.gistRepo.ListByUser(ctx, userID, page, limit)
}

func (s *GistService) ListPublicGists(ctx context.Context, page, limit int) ([]models.Gist, int, error) {
	return s.gistRepo.ListPublic(ctx, page, limit)
}

func (s *GistService) GetRawContent(ctx context.Context, shortCode, filename string) (string, error) {
	gist, err := s.gistRepo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}
	files, err := s.gistFileRepo.GetByGistID(ctx, gist.ID)
	if err != nil {
		return "", err
	}
	for _, f := range files {
		if f.Filename == filename {
			content, err := s.contentRepo.GetByHash(ctx, f.ContentHash)
			if err != nil {
				return "", err
			}
			return content.Body, nil
		}
	}
	return "", repository.ErrNotFound
}

func (s *GistService) ListGistVersions(ctx context.Context, shortCode string) ([]models.GistVersion, error) {
	gist, err := s.gistRepo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	return s.gistVersionRepo.GetByGistID(ctx, gist.ID)
}

func (s *GistService) GetGistVersion(ctx context.Context, shortCode string, versionNum int) (*models.GistVersion, error) {
	gist, err := s.gistRepo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	return s.gistVersionRepo.GetByVersion(ctx, gist.ID, versionNum)
}

func (s *GistService) ForkGist(ctx context.Context, userID uuid.UUID, originalGistID uuid.UUID) (*models.Gist, error) {
	original, err := s.gistRepo.GetByID(ctx, originalGistID)
	if err != nil {
		return nil, err
	}
	files, err := s.gistFileRepo.GetByGistID(ctx, originalGistID)
	if err != nil {
		return nil, err
	}

	shortCode, err := generateShortCode(8)
	if err != nil {
		return nil, err
	}

	forkedFrom := original.ID
	fork := &models.Gist{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       original.Title,
		Description: original.Description,
		IsPublic:    original.IsPublic,
		ShortCode:   shortCode,
		ForkedFrom:  &forkedFrom,
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := s.gistRepo.Create(ctx, fork); err != nil {
		return nil, err
	}

	var forkFiles []models.GistFile
	var fileIDs []string
	for _, f := range files {
		// Increment ref_count for shared content
		if err := s.contentRepo.Upsert(ctx, f.ContentHash, ""); err != nil {
			return nil, err
		}
		gf := models.GistFile{
			ID:           uuid.New(),
			GistID:       fork.ID,
			Filename:     f.Filename,
			Language:     f.Language,
			ContentHash:  f.ContentHash,
			DisplayOrder: f.DisplayOrder,
		}
		forkFiles = append(forkFiles, gf)
		fileIDs = append(fileIDs, gf.ID.String())
	}

	if err := s.gistFileRepo.CreateBatch(ctx, forkFiles); err != nil {
		return nil, err
	}

	if len(forkFiles) > 0 {
		version := &models.GistVersion{
			ID:            uuid.New(),
			GistID:        fork.ID,
			VersionNumber: 1,
			ContentHash:   forkFiles[0].ContentHash,
		}
		if err := s.gistVersionRepo.Create(ctx, version); err != nil {
			return nil, err
		}
	}

	if err := s.gistRepo.IncrementForkCount(ctx, originalGistID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	s.publishEvent("gist.created", fork.ID.String(), fileIDs)
	return fork, nil
}

type gistEvent struct {
	Event     string    `json:"event"`
	GistID    string    `json:"gist_id"`
	FileIDs   []string  `json:"file_ids,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func (s *GistService) publishEvent(event, gistID string, fileIDs []string) {
	if s.publisher == nil {
		return
	}
	body, _ := json.Marshal(gistEvent{
		Event:     event,
		GistID:    gistID,
		FileIDs:   fileIDs,
		Timestamp: time.Now().UTC(),
	})
	_ = s.publisher.Publish(context.Background(), "gist.events", event, body)
}

func generateShortCode(length int) (string, error) {
	result := make([]byte, length)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(base62Chars))))
		if err != nil {
			return "", err
		}
		result[i] = base62Chars[n.Int64()]
	}
	return string(result), nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
