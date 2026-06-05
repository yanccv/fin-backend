package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fin-ai/api/internal/config"
	"github.com/fin-ai/api/internal/handler"
	"github.com/fin-ai/api/internal/middleware"
	"github.com/fin-ai/api/internal/repository"
	"github.com/fin-ai/api/internal/router"
	"github.com/fin-ai/api/internal/service"
	"github.com/go-chi/chi/v5"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))

	repos, err := repository.NewRepositories(cfg)
	if err != nil {
		logger.Error("failed to connect to databases", "error", err)
		os.Exit(1)
	}
	defer repos.Close()

	svc := service.NewServices(cfg, repos)

	h := handler.NewHandlers(cfg, svc, repos)

	r := chi.NewRouter()
	middleware.Setup(r, cfg)
	router.Setup(r, h)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	sig := <-quit
	logger.Info("shutting down server", "signal", sig.String())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
}
