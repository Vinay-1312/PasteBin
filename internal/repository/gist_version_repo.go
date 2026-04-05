package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/snipshare/snipshare/internal/models"
)

type GistVersionRepo struct {
	db *pgxpool.Pool
}

func NewGistVersionRepo(db *pgxpool.Pool) *GistVersionRepo {
	return &GistVersionRepo{db: db}
}

func (r *GistVersionRepo) Create(ctx context.Context, v *models.GistVersion) error {
	query := `
		INSERT INTO gist_versions (id, gist_id, version_number, content_hash, commit_message, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING created_at`
	return r.db.QueryRow(ctx, query, v.ID, v.GistID, v.VersionNumber, v.ContentHash, v.CommitMessage).
		Scan(&v.CreatedAt)
}

func (r *GistVersionRepo) GetByGistID(ctx context.Context, gistID uuid.UUID) ([]models.GistVersion, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, gist_id, version_number, content_hash, commit_message, created_at
		 FROM gist_versions WHERE gist_id = $1 ORDER BY version_number DESC`,
		gistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []models.GistVersion
	for rows.Next() {
		var v models.GistVersion
		if err := rows.Scan(&v.ID, &v.GistID, &v.VersionNumber, &v.ContentHash, &v.CommitMessage, &v.CreatedAt); err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

func (r *GistVersionRepo) GetByVersion(ctx context.Context, gistID uuid.UUID, versionNum int) (*models.GistVersion, error) {
	var v models.GistVersion
	err := r.db.QueryRow(ctx,
		`SELECT id, gist_id, version_number, content_hash, commit_message, created_at
		 FROM gist_versions WHERE gist_id = $1 AND version_number = $2`,
		gistID, versionNum,
	).Scan(&v.ID, &v.GistID, &v.VersionNumber, &v.ContentHash, &v.CommitMessage, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}
	return &v, nil
}

func (r *GistVersionRepo) GetLatestVersion(ctx context.Context, gistID uuid.UUID) (*models.GistVersion, error) {
	var v models.GistVersion
	err := r.db.QueryRow(ctx,
		`SELECT id, gist_id, version_number, content_hash, commit_message, created_at
		 FROM gist_versions WHERE gist_id = $1 ORDER BY version_number DESC LIMIT 1`,
		gistID,
	).Scan(&v.ID, &v.GistID, &v.VersionNumber, &v.ContentHash, &v.CommitMessage, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get latest version: %w", err)
	}
	return &v, nil
}
