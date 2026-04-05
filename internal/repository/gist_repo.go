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

type GistRepo struct {
	db *pgxpool.Pool
}

func NewGistRepo(db *pgxpool.Pool) *GistRepo {
	return &GistRepo{db: db}
}

func (r *GistRepo) Create(ctx context.Context, gist *models.Gist) error {
	query := `
		INSERT INTO gists (id, user_id, title, description, is_public, short_code, forked_from, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		RETURNING view_count, fork_count, created_at, updated_at`
	return r.db.QueryRow(ctx, query,
		gist.ID, gist.UserID, gist.Title, gist.Description, gist.IsPublic, gist.ShortCode, gist.ForkedFrom,
	).Scan(&gist.ViewCount, &gist.ForkCount, &gist.CreatedAt, &gist.UpdatedAt)
}

func (r *GistRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Gist, error) {
	return r.scanOne(ctx, `SELECT `+gistCols+` FROM gists WHERE id = $1`, id)
}

func (r *GistRepo) GetByShortCode(ctx context.Context, shortCode string) (*models.Gist, error) {
	return r.scanOne(ctx, `SELECT `+gistCols+` FROM gists WHERE short_code = $1`, shortCode)
}

func (r *GistRepo) ListByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]models.Gist, int, error) {
	offset := (page - 1) * limit
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM gists WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx,
		`SELECT `+gistCols+` FROM gists WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	gists, err := scanGists(rows)
	return gists, total, err
}

func (r *GistRepo) ListPublic(ctx context.Context, page, limit int) ([]models.Gist, int, error) {
	offset := (page - 1) * limit
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM gists WHERE is_public = true`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx,
		`SELECT `+gistCols+` FROM gists WHERE is_public = true ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, 0, err
	}
	gists, err := scanGists(rows)
	return gists, total, err
}

func (r *GistRepo) Update(ctx context.Context, gist *models.Gist) error {
	query := `UPDATE gists SET title=$1, description=$2, is_public=$3, updated_at=NOW() WHERE id=$4 RETURNING updated_at`
	err := r.db.QueryRow(ctx, query, gist.Title, gist.Description, gist.IsPublic, gist.ID).Scan(&gist.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *GistRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Exec(ctx, `DELETE FROM gists WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete gist: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GistRepo) IncrementViewCount(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE gists SET view_count = view_count + 1 WHERE id = $1`, id)
	return err
}

func (r *GistRepo) IncrementForkCount(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE gists SET fork_count = fork_count + 1 WHERE id = $1`, id)
	return err
}

const gistCols = `id, user_id, title, description, is_public, short_code, view_count, fork_count, forked_from, created_at, updated_at`

func (r *GistRepo) scanOne(ctx context.Context, query string, args ...interface{}) (*models.Gist, error) {
	var g models.Gist
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&g.ID, &g.UserID, &g.Title, &g.Description, &g.IsPublic, &g.ShortCode,
		&g.ViewCount, &g.ForkCount, &g.ForkedFrom, &g.CreatedAt, &g.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan gist: %w", err)
	}
	return &g, nil
}

func scanGists(rows pgx.Rows) ([]models.Gist, error) {
	defer rows.Close()
	var gists []models.Gist
	for rows.Next() {
		var g models.Gist
		if err := rows.Scan(
			&g.ID, &g.UserID, &g.Title, &g.Description, &g.IsPublic, &g.ShortCode,
			&g.ViewCount, &g.ForkCount, &g.ForkedFrom, &g.CreatedAt, &g.UpdatedAt,
		); err != nil {
			return nil, err
		}
		gists = append(gists, g)
	}
	return gists, rows.Err()
}
