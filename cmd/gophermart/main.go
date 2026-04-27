package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/SatzhanDev/gophermart/internal/config"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
)

const (
	defaultMaxOpenConns    = 10
	defaultMaxIdleConns    = 5
	defaultConnMaxLifetime = 5 * time.Minute
	migrationsPath         = "./migrations"
)

func main() {
	cfg := config.Parse()

	if cfg.DatabaseURI == "" {
		log.Fatal("DATABASE_URI or -d is required")
	}

	db, err := postgres.NewDB(postgres.Config{
		DSN:             cfg.DatabaseURI,
		MaxOpenConns:    defaultMaxOpenConns,
		MaxIdleConns:    defaultMaxIdleConns,
		ConnMaxLifetime: defaultConnMaxLifetime,
	})

	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	defer db.Close()

	if err := postgres.RunMigrations(db, migrationsPath); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	log.Printf("gophermart server running on %s", cfg.RunAddress)

	if err := http.ListenAndServe(cfg.RunAddress, mux); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
	log.Printf("gophermart server running on %q", cfg.RunAddress)
}
