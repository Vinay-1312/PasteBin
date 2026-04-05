package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/snipshare/snipshare/internal/models"
)

type GistFileRepo struct {
	db *pgxpool.Pool
}

func NewGistFileRepo(db *pgxpool.Pool) *GistFileRepo {
	return &GistFileRepo{db: db}
}

// CreateBatch bulk-inserts gist files.
func (r *GistFileRepo) CreateBatch(ctx context.Context, files []models.GistFile) error {
	for _, f := range files {
		_, err := r.db.Exec(ctx,
			`INSERT INTO gist_files (id, gist_id, filename, language, content_hash, display_order, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())`,
			f.ID, f.GistID, f.Filename, f.Language, f.ContentHash, f.DisplayOrder,
		)
		if err != nil {
			return fmt.Errorf("insert gist_file %s: %w", f.Filename, err)
		}
	}
	return nil
}

func (r *GistFileRepo) GetByGistID(ctx context.Context, gistID uuid.UUID) ([]models.GistFile, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, gist_id, filename, language, content_hash, rendered_html, display_order, created_at, updated_at
		 FROM gist_files WHERE gist_id = $1 ORDER BY display_order`,
		gistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.GistFile
	for rows.Next() {
		var f models.GistFile
		if err := rows.Scan(&f.ID, &f.GistID, &f.Filename, &f.Language, &f.ContentHash,
			&f.RenderedHTML, &f.DisplayOrder, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func (r *GistFileRepo) UpdateRenderedHTML(ctx context.Context, fileID uuid.UUID, html string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE gist_files SET rendered_html = $1, updated_at = NOW() WHERE id = $2`,
		html, fileID)
	return err
}

func (r *GistFileRepo) DeleteByGistID(ctx context.Context, gistID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM gist_files WHERE gist_id = $1`, gistID)
	return err
}
