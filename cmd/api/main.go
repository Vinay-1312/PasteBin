package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/snipshare/snipshare/internal/cache"
	"github.com/snipshare/snipshare/internal/config"
	"github.com/snipshare/snipshare/internal/database"
	"github.com/snipshare/snipshare/internal/handler"
	"github.com/snipshare/snipshare/internal/middleware"
	"github.com/snipshare/snipshare/internal/queue"
	"github.com/snipshare/snipshare/internal/repository"
	"github.com/snipshare/snipshare/internal/search"
	"github.com/snipshare/snipshare/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	// Database
	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Cache
	cacheClient := cache.NewCache(cfg.Redis)
	gistCache := cache.NewGistCache(cacheClient)

	// RabbitMQ publisher (optional — API can start without it)
	var publisher *queue.Publisher
	publisher, err = queue.NewPublisher(cfg.RabbitMQ.URL)
	if err != nil {
		slog.Warn("failed to connect to rabbitmq, continuing without queue", "error", err)
	} else {
		defer publisher.Close()
	}

	// Elasticsearch
	searchClient, err := search.NewClient(cfg.Elastic)
	if err != nil {
		slog.Warn("failed to create elasticsearch client", "error", err)
	} else {
		if err := searchClient.EnsureIndex(context.Background()); err != nil {
			slog.Warn("failed to ensure elasticsearch index", "error", err)
		}
	}

	// Repositories
	userRepo := repository.NewUserRepo(pool)
	gistRepo := repository.NewGistRepo(pool)
	gistFileRepo := repository.NewGistFileRepo(pool)
	gistVersionRepo := repository.NewGistVersionRepo(pool)
	contentRepo := repository.NewContentRepo(pool)
	apiKeyRepo := repository.NewAPIKeyRepo(pool)

	// Services
	authSvc := service.NewAuthService(userRepo, apiKeyRepo, cfg.JWT)
	gistSvc := service.NewGistService(pool, gistRepo, gistFileRepo, gistVersionRepo, contentRepo, userRepo, publisher)

	// Handlers
	authHandler := handler.NewAuthHandler(authSvc)
	gistHandler := handler.NewGistHandler(gistSvc, gistCache)
	userHandler := handler.NewUserHandler(userRepo, gistSvc)
	searchHandler := handler.NewSearchHandler(searchClient)

	// Rate limiter
	rl := middleware.NewRateLimiter(cacheClient.Client())

	// Router
	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(middleware.CORS(cfg.Server.AllowedOrigins))

	r.Route("/api/v1", func(r chi.Router) {
		// Auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Use(rl.RateLimit(30, "rl:anon"))
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)

			r.Group(func(r chi.Router) {
				r.Use(middleware.JWTAuth(authSvc))
				r.Post("/api-keys", authHandler.CreateAPIKey)
				r.Get("/api-keys", authHandler.ListAPIKeys)
				r.Delete("/api-keys/{id}", authHandler.DeleteAPIKey)
			})
		})

		// Gist routes
		r.Route("/gists", func(r chi.Router) {
			r.With(middleware.OptionalAuth(authSvc), rl.RateLimit(30, "rl:anon")).Get("/", gistHandler.ListPublic)
			r.With(middleware.JWTAuth(authSvc), rl.RateLimit(120, "rl:auth")).Post("/", gistHandler.Create)

			r.Route("/{shortCode}", func(r chi.Router) {
				r.With(middleware.OptionalAuth(authSvc), rl.RateLimit(60, "rl:gist")).Get("/", gistHandler.GetByShortCode)
				r.Get("/raw/{filename}", gistHandler.GetRawFile)
				r.With(middleware.JWTAuth(authSvc)).Put("/", gistHandler.Update)
				r.With(middleware.JWTAuth(authSvc)).Delete("/", gistHandler.Delete)
				r.With(middleware.JWTAuth(authSvc)).Post("/fork", gistHandler.Fork)
				r.Get("/versions", gistHandler.ListVersions)
				r.Get("/versions/{version}", gistHandler.GetVersion)
			})
		})

		// User routes
		r.Route("/users", func(r chi.Router) {
			r.Get("/{username}", userHandler.GetProfile)
			r.Get("/{username}/gists", userHandler.ListUserGists)
		})

		r.Route("/me", func(r chi.Router) {
			r.Use(middleware.JWTAuth(authSvc))
			r.Get("/", userHandler.GetMe)
			r.Put("/", userHandler.UpdateMe)
		})

		// Search
		r.Get("/search", searchHandler.Search)
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("API server listening", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
	slog.Info("server stopped")
}
