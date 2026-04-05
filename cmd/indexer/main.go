package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"github.com/snipshare/snipshare/internal/config"
	"github.com/snipshare/snipshare/internal/database"
	"github.com/snipshare/snipshare/internal/repository"
	"github.com/snipshare/snipshare/internal/search"
)

type debeziumEnvelope struct {
	Op     string          `json:"op"`
	Before json.RawMessage `json:"before"`
	After  json.RawMessage `json:"after"`
	Source struct {
		Table string `json:"table"`
	} `json:"source"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	searchClient, err := search.NewClient(cfg.Elastic)
	if err != nil {
		slog.Error("failed to create elasticsearch client", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := searchClient.EnsureIndex(ctx); err != nil {
		slog.Warn("failed to ensure index", "error", err)
	}

	gistRepo := repository.NewGistRepo(pool)
	gistFileRepo := repository.NewGistFileRepo(pool)
	userRepo := repository.NewUserRepo(pool)
	contentRepo := repository.NewContentRepo(pool)

	topics := []string{
		"dbserver.public.gists",
		"dbserver.public.gist_files",
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Kafka.Brokers,
		GroupID:        cfg.Kafka.GroupID,
		GroupTopics:    topics,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	defer reader.Close()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for {
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				slog.Error("kafka read error", "error", err)
				continue
			}
			if err := processMessage(ctx, msg, gistRepo, gistFileRepo, userRepo, contentRepo, searchClient); err != nil {
				slog.Error("process message error", "topic", msg.Topic, "error", err)
			}
		}
	}()

	slog.Info("CDC indexer running", "topics", topics)
	<-quit
	slog.Info("indexer shutting down")
}

func processMessage(
	ctx context.Context,
	msg kafka.Message,
	gistRepo *repository.GistRepo,
	gistFileRepo *repository.GistFileRepo,
	userRepo *repository.UserRepo,
	contentRepo *repository.ContentRepo,
	searchClient *search.Client,
) error {
	if len(msg.Value) == 0 {
		return nil
	}
	var envelope debeziumEnvelope
	if err := json.Unmarshal(msg.Value, &envelope); err != nil {
		return fmt.Errorf("unmarshal debezium envelope: %w", err)
	}
	switch msg.Topic {
	case "dbserver.public.gists":
		return handleGistCDC(ctx, envelope, gistRepo, gistFileRepo, userRepo, contentRepo, searchClient)
	case "dbserver.public.gist_files":
		return handleGistFileCDC(ctx, envelope, gistRepo, gistFileRepo, userRepo, contentRepo, searchClient)
	}
	return nil
}

func handleGistCDC(
	ctx context.Context,
	env debeziumEnvelope,
	gistRepo *repository.GistRepo,
	gistFileRepo *repository.GistFileRepo,
	userRepo *repository.UserRepo,
	contentRepo *repository.ContentRepo,
	searchClient *search.Client,
) error {
	switch env.Op {
	case "d":
		var row struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(env.Before, &row); err != nil {
			return err
		}
		return searchClient.DeleteDocument(ctx, search.GistIndex, row.ID)
	case "c", "u", "r":
		var row struct {
			ID       string `json:"id"`
			IsPublic bool   `json:"is_public"`
		}
		if err := json.Unmarshal(env.After, &row); err != nil {
			return err
		}
		if !row.IsPublic {
			_ = searchClient.DeleteDocument(ctx, search.GistIndex, row.ID)
			return nil
		}
		return indexGist(ctx, row.ID, gistRepo, gistFileRepo, userRepo, contentRepo, searchClient)
	}
	return nil
}

func handleGistFileCDC(
	ctx context.Context,
	env debeziumEnvelope,
	gistRepo *repository.GistRepo,
	gistFileRepo *repository.GistFileRepo,
	userRepo *repository.UserRepo,
	contentRepo *repository.ContentRepo,
	searchClient *search.Client,
) error {
	var row struct {
		GistID string `json:"gist_id"`
	}
	data := env.After
	if env.Op == "d" {
		data = env.Before
	}
	if err := json.Unmarshal(data, &row); err != nil {
		return err
	}
	return indexGist(ctx, row.GistID, gistRepo, gistFileRepo, userRepo, contentRepo, searchClient)
}

func indexGist(
	ctx context.Context,
	gistIDStr string,
	gistRepo *repository.GistRepo,
	gistFileRepo *repository.GistFileRepo,
	userRepo *repository.UserRepo,
	contentRepo *repository.ContentRepo,
	searchClient *search.Client,
) error {
	gistID, err := uuid.Parse(gistIDStr)
	if err != nil {
		return fmt.Errorf("parse gist id: %w", err)
	}

	gist, err := gistRepo.GetByID(ctx, gistID)
	if err != nil {
		return fmt.Errorf("get gist: %w", err)
	}

	files, err := gistFileRepo.GetByGistID(ctx, gist.ID)
	if err != nil {
		return fmt.Errorf("get files: %w", err)
	}

	author, _ := userRepo.GetByID(ctx, gist.UserID)
	username := ""
	if author != nil {
		username = author.Username
	}

	var fileDocs []search.GistFileDoc
	for _, f := range files {
		body := ""
		if content, err := contentRepo.GetByHash(ctx, f.ContentHash); err == nil {
			body = content.Body
		}
		fileDocs = append(fileDocs, search.GistFileDoc{
			Filename: f.Filename,
			Language: f.Language,
			Content:  body,
		})
	}

	desc := ""
	if gist.Description != nil {
		desc = *gist.Description
	}

	doc := search.GistDocument{
		GistID:      gist.ID.String(),
		ShortCode:   gist.ShortCode,
		Title:       gist.Title,
		Description: desc,
		Username:    username,
		Files:       fileDocs,
		IsPublic:    gist.IsPublic,
		Tags:        []string{},
		ViewCount:   gist.ViewCount,
		CreatedAt:   gist.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   gist.UpdatedAt.Format(time.RFC3339),
	}

	return searchClient.IndexDocument(ctx, search.GistIndex, gist.ID.String(), doc)
}
