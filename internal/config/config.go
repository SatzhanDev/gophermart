package config

import (
	"flag"
	"os"
	"strings"
)

type Config struct {
	RunAddress           string
	DatabaseURI          string
	AccrualSystemAddress string
	JWTSecret            string
	CORSAllowedOrigins   []string
}

func Parse() Config {
	var cfg Config

	flag.StringVar(&cfg.RunAddress, "a", "localhost:8080", "server run address")
	flag.StringVar(&cfg.DatabaseURI, "d", "", "database URI")
	flag.StringVar(&cfg.AccrualSystemAddress, "r", "", "accural system address")
	flag.StringVar(&cfg.JWTSecret, "j", "dev-secret", "JWT secret")

	flag.Parse()

	if v := os.Getenv("RUN_ADDRESS"); v != "" {
		cfg.RunAddress = v
	}
	if v := os.Getenv("DATABASE_URI"); v != "" {
		cfg.DatabaseURI = v
	}
	if v := os.Getenv("ACCRUAL_SYSTEM_ADDRESS"); v != "" {
		cfg.AccrualSystemAddress = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}

	corsOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if corsOrigins == "" {
		corsOrigins = "http://localhost:8082"
	}
	origins := strings.Split(corsOrigins, ",")

	cfg.CORSAllowedOrigins = make([]string, 0, len(origins))
	for _, origin := range origins {
		cfg.CORSAllowedOrigins = append(
			cfg.CORSAllowedOrigins,
			strings.TrimSpace(origin),
		)
	}

	return cfg
}
