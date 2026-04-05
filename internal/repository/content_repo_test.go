package repository_test

import (
	"context"
	"testing"

	"github.com/snipshare/snipshare/internal/repository"
)

func TestContentRepo_Upsert_Deduplication(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	runMigrations(t, db)

	userRepo := repository.NewUserRepo(db)
	user := newTestUser(t)
	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	contentRepo := repository.NewContentRepo(db)
	hash := "abc123def456"
	body := "print('hello')"

	// First upsert — creates with ref_count=1
	if err := contentRepo.Upsert(context.Background(), hash, body); err != nil {
		t.Fatalf("first upsert: %v", err)
	}

	c1, err := contentRepo.GetByHash(context.Background(), hash)
	if err != nil {
		t.Fatalf("get after first upsert: %v", err)
	}
	if c1.RefCount != 1 {
		t.Errorf("expected ref_count=1, got %d", c1.RefCount)
	}

	// Second upsert — increments ref_count
	if err := contentRepo.Upsert(context.Background(), hash, body); err != nil {
		t.Fatalf("second upsert: %v", err)
	}

	c2, err := contentRepo.GetByHash(context.Background(), hash)
	if err != nil {
		t.Fatalf("get after second upsert: %v", err)
	}
	if c2.RefCount != 2 {
		t.Errorf("expected ref_count=2, got %d", c2.RefCount)
	}
}

func TestContentRepo_DecrementRefCount(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	runMigrations(t, db)

	contentRepo := repository.NewContentRepo(db)
	hash := "decrement_test_hash"

	if err := contentRepo.Upsert(context.Background(), hash, "content"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := contentRepo.DecrementRefCount(context.Background(), hash); err != nil {
		t.Fatalf("decrement: %v", err)
	}

	c, err := contentRepo.GetByHash(context.Background(), hash)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if c.RefCount != 0 {
		t.Errorf("expected ref_count=0, got %d", c.RefCount)
	}
}

func TestContentRepo_DeleteOrphans(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	runMigrations(t, db)

	contentRepo := repository.NewContentRepo(db)
	hash := "orphan_hash_test"

	if err := contentRepo.Upsert(context.Background(), hash, "orphaned content"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := contentRepo.DecrementRefCount(context.Background(), hash); err != nil {
		t.Fatalf("decrement: %v", err)
	}

	// Since grace period is 24h, orphan won't be deleted immediately
	// Just verify the function runs without error
	n, err := contentRepo.DeleteOrphans(context.Background())
	if err != nil {
		t.Fatalf("delete orphans: %v", err)
	}
	t.Logf("deleted %d orphans (expected 0 due to 24h grace period)", n)
}
