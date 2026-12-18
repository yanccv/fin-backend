package middleware

import (
	"log/slog"

	"github.com/fin-ai/api/internal/config"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func Setup(r *chi.Mux, cfg *config.Config) {
	logger := slog.Default()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(Logger(logger))
	r.Use(chimw.Recoverer)
	r.Use(SecurityHeaders)
	r.Use(CORSHandler(cfg))
	r.Use(RateLimit(NewRateLimiter(cfg.RateLimitRPS)))
	r.Use(chimw.Timeout(cfg.ReadTimeout))
}
