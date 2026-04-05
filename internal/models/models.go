package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	Username     string     `db:"username" json:"username"`
	Email        string     `db:"email" json:"email"`
	PasswordHash string     `db:"password_hash" json:"-"`
	AvatarURL    *string    `db:"avatar_url" json:"avatar_url"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

type Gist struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	UserID      uuid.UUID  `db:"user_id" json:"user_id"`
	Title       string     `db:"title" json:"title"`
	Description *string    `db:"description" json:"description"`
	IsPublic    bool       `db:"is_public" json:"is_public"`
	ShortCode   string     `db:"short_code" json:"short_code"`
	ViewCount   int64      `db:"view_count" json:"view_count"`
	ForkCount   int64      `db:"fork_count" json:"fork_count"`
	ForkedFrom  *uuid.UUID `db:"forked_from" json:"forked_from"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type GistFile struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	GistID       uuid.UUID  `db:"gist_id" json:"gist_id"`
	Filename     string     `db:"filename" json:"filename"`
	Language     string     `db:"language" json:"language"`
	ContentHash  string     `db:"content_hash" json:"content_hash"`
	RenderedHTML *string    `db:"rendered_html" json:"rendered_html"`
	DisplayOrder int        `db:"display_order" json:"display_order"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

type Content struct {
	Hash      string    `db:"hash" json:"hash"`
	Body      string    `db:"body" json:"body"`
	RefCount  int       `db:"ref_count" json:"ref_count"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type GistVersion struct {
	ID            uuid.UUID `db:"id" json:"id"`
	GistID        uuid.UUID `db:"gist_id" json:"gist_id"`
	VersionNumber int       `db:"version_number" json:"version_number"`
	ContentHash   string    `db:"content_hash" json:"content_hash"`
	CommitMessage *string   `db:"commit_message" json:"commit_message"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

type APIKey struct {
	ID         uuid.UUID  `db:"id" json:"id"`
	UserID     uuid.UUID  `db:"user_id" json:"user_id"`
	KeyHash    string     `db:"key_hash" json:"-"`
	Label      string     `db:"label" json:"label"`
	LastUsedAt *time.Time `db:"last_used_at" json:"last_used_at"`
	ExpiresAt  *time.Time `db:"expires_at" json:"expires_at"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
}

// GistWithFiles aggregates a gist with its files
type GistWithFiles struct {
	Gist
	Files  []GistFile `json:"files"`
	Author *User      `json:"author,omitempty"`
}
