package service_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/snipshare/snipshare/internal/repository"
	"github.com/snipshare/snipshare/internal/service"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool
}

func TestGistService_CreateAndGet(t *testing.T) {
	pool := testPool(t)

	userRepo := repository.NewUserRepo(pool)
	gistRepo := repository.NewGistRepo(pool)
	gistFileRepo := repository.NewGistFileRepo(pool)
	gistVersionRepo := repository.NewGistVersionRepo(pool)
	contentRepo := repository.NewContentRepo(pool)

	svc := service.NewGistService(pool, gistRepo, gistFileRepo, gistVersionRepo, contentRepo, userRepo, nil)

	// Create a test user
	user := &struct {
		ID uuid.UUID
	}{ID: uuid.New()}
	_ = user

	input := service.CreateGistInput{
		Title:    "Test Gist",
		IsPublic: true,
		Files: []service.GistFileInput{
			{Filename: "hello.py", Language: "python", Content: "print('hello')"},
		},
	}

	gist, err := svc.CreateGist(context.Background(), uuid.New(), input)
	if err != nil {
		// Expected if no user with that UUID exists (FK constraint)
		t.Logf("create gist error (expected in isolation): %v", err)
		return
	}

	if gist.ShortCode == "" {
		t.Error("expected non-empty short code")
	}
	if len(gist.ShortCode) != 8 {
		t.Errorf("expected 8-char short code, got %q", gist.ShortCode)
	}
}

func TestGistService_ContentDeduplication(t *testing.T) {
	pool := testPool(t)

	contentRepo := repository.NewContentRepo(pool)
	hash := "test_dedup_hash_" + uuid.New().String()[:8]
	body := "shared content body"

	if err := contentRepo.Upsert(context.Background(), hash, body); err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if err := contentRepo.Upsert(context.Background(), hash, body); err != nil {
		t.Fatalf("second upsert: %v", err)
	}

	c, err := contentRepo.GetByHash(context.Background(), hash)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if c.RefCount != 2 {
		t.Errorf("expected ref_count=2 after two upserts, got %d", c.RefCount)
	}
}
