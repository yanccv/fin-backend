package middleware

import (
	"net/http"

	"github.com/fin-ai/api/internal/config"
	"github.com/go-chi/cors"
)

func CORSHandler(cfg *config.Config) func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "X-Requested-With", "Content-Type", "Accept", "Authorization"},
		ExposedHeaders:   []string{"X-Renewed-Token"},
		AllowCredentials: true,
		MaxAge:           86400,
	})
}
