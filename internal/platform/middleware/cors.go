package middleware

import (
	"net/http"

	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/config"
	"github.com/rs/cors"
)

func NewCORS(cfg config.Config) *cors.Cors {
	return cors.New(cors.Options{
		AllowedOrigins: []string{cfg.FrontendURL},
		AllowedHeaders: []string{
			"Accept",
			"Content-Type",
			"Origin",
			"X-CSRF-Token",
			config.HeaderRequestID,
		},
		// Exposed so the SPA can read the id off a failed response and quote it.
		ExposedHeaders: []string{config.HeaderRequestID},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
			http.MethodHead,
		},
		AllowCredentials: true,
	})
}
