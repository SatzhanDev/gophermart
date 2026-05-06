package config

import (
	"flag"
	"os"
)

type Config struct {
	RunAddress           string
	DatabaseURI          string
	AccuralSystemAddress string
	JWTSecret            string
}

func Parse() Config {
	var cfg Config

	flag.StringVar(&cfg.RunAddress, "a", "localhost:8080", "server run address")
	flag.StringVar(&cfg.DatabaseURI, "d", "", "database URI")
	flag.StringVar(&cfg.AccuralSystemAddress, "r", "", "accural system address")
	flag.StringVar(&cfg.JWTSecret, "j", "dev-secret", "JWT secret")

	flag.Parse()

	if v := os.Getenv("RUN_ADDRESS"); v != "" {
		cfg.RunAddress = v
	}
	if v := os.Getenv("DATABASE_URI"); v != "" {
		cfg.DatabaseURI = v
	}
	if v := os.Getenv("ACCRUAL_SYSTEM_ADDRESS"); v != "" {
		cfg.AccuralSystemAddress = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}

	return cfg
}
