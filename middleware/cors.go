package middleware

import (
	"net/http"

	"github.com/SatzhanDev/gophermart/internal/config"
	"github.com/go-chi/cors"
)

const corsMaxAge = 300

func NewCORS(cfg config.Config) func(http.Handler) http.Handler {

	return cors.Handler(cors.Options{
		AllowedOrigins: cfg.CORSAllowedOrigins,
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"Content-Encoding",
		},
		ExposedHeaders: []string{
			"Authorization",
		},
		AllowCredentials: true,
		MaxAge:           corsMaxAge,
	})

}
