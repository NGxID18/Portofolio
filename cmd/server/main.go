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

	"github.com/NGxID18/Portofolio/internal/config"
	"github.com/NGxID18/Portofolio/internal/handler"
	"github.com/NGxID18/Portofolio/internal/store"
	"github.com/NGxID18/Portofolio/internal/telemetry"
	"github.com/NGxID18/Portofolio/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config_load_failed", "error", err)
		os.Exit(1)
	}

	var logHandler slog.Handler
	if cfg.IsDevelopment() {
		logHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	logger := slog.New(logHandler)

	tel := telemetry.NewCollector(cfg.HostLabel, cfg.TelemetryFullKernel)
	contentStore := store.NewSeedContentStore()
	cliLimiter := store.NewMemoryRateLimiter(30, time.Minute)

	h, err := handler.New(cfg, logger, tel, contentStore, contentStore, cliLimiter, web.StaticFS)
	if err != nil {
		logger.Error("handler_init_failed", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("server_starting", "addr", cfg.Addr(), "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server_listen_failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("server_shutting_down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server_graceful_shutdown_failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server_stopped")
}
