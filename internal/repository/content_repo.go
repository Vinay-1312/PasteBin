package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/snipshare/snipshare/internal/models"
)

type ContentRepo struct {
	db *pgxpool.Pool
}

func NewContentRepo(db *pgxpool.Pool) *ContentRepo {
	return &ContentRepo{db: db}
}

// Upsert inserts a new content row or increments ref_count if the hash already exists.
func (r *ContentRepo) Upsert(ctx context.Context, hash, body string) error {
	query := `
		INSERT INTO contents (hash, body, ref_count, created_at)
		VALUES ($1, $2, 1, NOW())
		ON CONFLICT (hash) DO UPDATE SET ref_count = contents.ref_count + 1`
	_, err := r.db.Exec(ctx, query, hash, body)
	return err
}

func (r *ContentRepo) GetByHash(ctx context.Context, hash string) (*models.Content, error) {
	var c models.Content
	query := `SELECT hash, body, ref_count, created_at FROM contents WHERE hash = $1`
	err := r.db.QueryRow(ctx, query, hash).Scan(&c.Hash, &c.Body, &c.RefCount, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get content by hash: %w", err)
	}
	return &c, nil
}

// DecrementRefCount decrements the ref_count for the given content hash.
func (r *ContentRepo) DecrementRefCount(ctx context.Context, hash string) error {
	_, err := r.db.Exec(ctx, `UPDATE contents SET ref_count = ref_count - 1 WHERE hash = $1`, hash)
	return err
}

// DeleteOrphans deletes content rows where ref_count <= 0 with a 24-hour grace period.
func (r *ContentRepo) DeleteOrphans(ctx context.Context) (int64, error) {
	result, err := r.db.Exec(ctx,
		`DELETE FROM contents WHERE ref_count <= 0 AND created_at < NOW() - INTERVAL '24 hours'`)
	if err != nil {
		return 0, fmt.Errorf("delete orphans: %w", err)
	}
	return result.RowsAffected(), nil
}
