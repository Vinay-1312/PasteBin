package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/google/uuid"
	"github.com/snipshare/snipshare/internal/cache"
	"github.com/snipshare/snipshare/internal/config"
	"github.com/snipshare/snipshare/internal/database"
	"github.com/snipshare/snipshare/internal/queue"
	"github.com/snipshare/snipshare/internal/repository"
)

type gistEvent struct {
	Event     string    `json:"event"`
	GistID    string    `json:"gist_id"`
	FileIDs   []string  `json:"file_ids"`
	Timestamp time.Time `json:"timestamp"`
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

	cacheClient := cache.NewCache(cfg.Redis)
	gistCache := cache.NewGistCache(cacheClient)
	gistFileRepo := repository.NewGistFileRepo(pool)
	contentRepo := repository.NewContentRepo(pool)
	gistRepo := repository.NewGistRepo(pool)

	consumer, err := queue.NewConsumer(cfg.RabbitMQ.URL, 5)
	if err != nil {
		slog.Error("failed to connect to rabbitmq", "error", err)
		os.Exit(1)
	}
	defer consumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Syntax highlighting worker
	go func() {
		if err := consumer.Consume("worker.highlight", func(msg []byte) error {
			var event gistEvent
			if err := json.Unmarshal(msg, &event); err != nil {
				return fmt.Errorf("unmarshal event: %w", err)
			}
			return processHighlight(ctx, event, gistFileRepo, contentRepo, gistCache, gistRepo)
		}); err != nil {
			slog.Error("highlight consumer error", "error", err)
		}
	}()

	// Cleanup worker
	go func() {
		if err := consumer.Consume("worker.cleanup", func(msg []byte) error {
			var event gistEvent
			if err := json.Unmarshal(msg, &event); err != nil {
				return fmt.Errorf("unmarshal event: %w", err)
			}
			slog.Info("gist deleted", "gist_id", event.GistID)
			return nil
		}); err != nil {
			slog.Error("cleanup consumer error", "error", err)
		}
	}()

	// View count flusher
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				flushViewCounts(ctx, gistCache, gistRepo)
			case <-ctx.Done():
				return
			}
		}
	}()

	// Orphan cleanup
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cleanOrphans(ctx, contentRepo)
			case <-ctx.Done():
				return
			}
		}
	}()

	slog.Info("worker service running")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("worker shutting down")
}

func processHighlight(
	ctx context.Context,
	event gistEvent,
	gistFileRepo *repository.GistFileRepo,
	contentRepo *repository.ContentRepo,
	gistCache *cache.GistCache,
	gistRepo *repository.GistRepo,
) error {
	for _, fileIDStr := range event.FileIDs {
		fileID, err := uuid.Parse(fileIDStr)
		if err != nil {
			slog.Warn("invalid file ID", "file_id", fileIDStr)
			continue
		}

		gistID, err := uuid.Parse(event.GistID)
		if err != nil {
			continue
		}

		files, err := gistFileRepo.GetByGistID(ctx, gistID)
		if err != nil {
			return fmt.Errorf("get files: %w", err)
		}

		for _, f := range files {
			if f.ID != fileID {
				continue
			}
			content, err := contentRepo.GetByHash(ctx, f.ContentHash)
			if err != nil {
				slog.Warn("content not found", "hash", f.ContentHash)
				continue
			}

			highlighted, err := highlightCode(content.Body, f.Language, f.Filename)
			if err != nil {
				slog.Warn("highlight failed", "file", f.Filename, "error", err)
				continue
			}

			if err := gistFileRepo.UpdateRenderedHTML(ctx, f.ID, highlighted); err != nil {
				return fmt.Errorf("update rendered html: %w", err)
			}
			slog.Info("highlighted file", "file", f.Filename)
		}

		// Invalidate cache for this gist
		gist, err := gistRepo.GetByID(ctx, gistID)
		if err == nil {
			_ = gistCache.InvalidateGist(ctx, gist.ShortCode)
		}
	}
	return nil
}

func highlightCode(code, language, filename string) (string, error) {
	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Match(filename)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}

	style := styles.Get("github")
	if style == nil {
		style = styles.Fallback
	}

	formatter := html.New(html.WithLineNumbers(true), html.WithClasses(true))

	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func flushViewCounts(ctx context.Context, gistCache *cache.GistCache, gistRepo *repository.GistRepo) {
	counts, err := gistCache.FlushViewCounts(ctx)
	if err != nil {
		slog.Error("flush view counts failed", "error", err)
		return
	}
	for gistIDStr, count := range counts {
		gistID, err := uuid.Parse(gistIDStr)
		if err != nil {
			continue
		}
		for i := int64(0); i < count; i++ {
			_ = gistRepo.IncrementViewCount(ctx, gistID)
		}
	}
	if len(counts) > 0 {
		slog.Info("flushed view counts", "gists", len(counts))
	}
}

func cleanOrphans(ctx context.Context, contentRepo *repository.ContentRepo) {
	n, err := contentRepo.DeleteOrphans(ctx)
	if err != nil {
		slog.Error("orphan cleanup failed", "error", err)
		return
	}
	slog.Info("orphan content cleanup", "deleted", n)
}
