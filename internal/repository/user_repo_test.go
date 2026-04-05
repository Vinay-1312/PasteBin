package repository_test

import (
	"context"
	"testing"

	"github.com/snipshare/snipshare/internal/repository"
)

func TestUserRepo_CreateAndGet(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	runMigrations(t, db)

	repo := repository.NewUserRepo(db)
	user := newTestUser(t)

	if err := repo.Create(context.Background(), user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	got, err := repo.GetByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.Username != user.Username {
		t.Errorf("username mismatch: got %q, want %q", got.Username, user.Username)
	}

	byEmail, err := repo.GetByEmail(context.Background(), user.Email)
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if byEmail.ID != user.ID {
		t.Error("ID mismatch on get by email")
	}
}

func TestUserRepo_NotFound(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	repo := repository.NewUserRepo(db)
	_, err := repo.GetByEmail(context.Background(), "nonexistent@example.com")
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUserRepo_DuplicateEmail(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	runMigrations(t, db)

	repo := repository.NewUserRepo(db)
	user1 := newTestUser(t)
	if err := repo.Create(context.Background(), user1); err != nil {
		t.Fatalf("create first user: %v", err)
	}

	user2 := newTestUser(t)
	user2.Email = user1.Email // duplicate email

	err := repo.Create(context.Background(), user2)
	if err == nil {
		t.Error("expected error on duplicate email, got nil")
	}
}
