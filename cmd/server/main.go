package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/nguyentanvinh/recommendations-be/backend/docs/swagger"
	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/config"
	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/db"
	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/logger"
	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/middleware"
	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/router"
)

// @title			Recommendations API
// @version		1.0
// @description	REST API over the gm_places dataset: food and drink venues
// @description	collected by a scraper. Lists are keyset paged via metadata.next_cursor.
// @host			localhost:9998
// @BasePath		/api/v1
// @schemes		http https
// @accept			json
// @produce		json
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	config, err := config.Load()

	if err != nil {
		slog.Error("config: load failed", "err", err)
		os.Exit(1)
	}

	configured, levelErr := logger.New(config.Env, config.Logger.Level)
	slog.SetDefault(configured)
	if levelErr != nil {
		slog.Warn("logger: falling back to info", "err", levelErr)
	}

	pool, err := db.Connect(ctx, config)
	if err != nil {
		slog.Error("database: connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("database: connected", "target", config.RedactedDatabaseTarget())

	r := &router.Router{
		Config: config,
		Pool:   pool,
	}

	routes := r.NewRouter()

	cors := middleware.NewCORS(*config)

	server := &http.Server{
		Addr:              config.ServerPort(),
		Handler:           cors.Handler(routes),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	metricsServer := &http.Server{
		Addr:              config.MetricsServerPort(),
		Handler:           router.NewMetricsRouter(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("server: listening", "addr", config.ServerPort(), "env", config.Env, "image", config.Image)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server: listen failed", "err", err)
			os.Exit(1)
		}
	}()

	go func() {
		slog.Info("metrics server: listening", "addr", config.MetricsServerPort())
		if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("metrics server: listen failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("server: shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server: shutdown failed", "err", err)
	}
	if err := metricsServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("metrics server: shutdown failed", "err", err)
	}
}
