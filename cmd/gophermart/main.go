package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/SatzhanDev/gophermart/internal/accrual"
	"github.com/SatzhanDev/gophermart/internal/config"
	"github.com/SatzhanDev/gophermart/internal/handler"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
	"github.com/SatzhanDev/gophermart/internal/service"
	"github.com/SatzhanDev/gophermart/middleware"
	"github.com/go-chi/chi/v5"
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
	userRepo := postgres.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	authHandler := handler.NewAuthHandler(authService)

	orderRepo := postgres.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo)
	ordersHandler := handler.NewOrdersHandler(orderService)

	withdrawalRepo := postgres.NewWithdrawalRepository(db)

	balanceService := service.NewBalanceService(orderRepo, withdrawalRepo)
	withdrawalService := service.NewWithdrawalService(withdrawalRepo, balanceService)

	balanceHandler := handler.NewBalanceHandler(balanceService)
	withdrawalHandler := handler.NewWithdrawalHandler(withdrawalService)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if cfg.AccuralSystemAddress != "" {
		accrualClient := accrual.NewClient(cfg.AccuralSystemAddress)
		accrualProcessor := service.NewAccrualProcessor(orderRepo, accrualClient)
		accrualProcessor.Start(ctx, time.Second)
	}

	r := chi.NewRouter()

	r.Post("/api/user/register", authHandler.Register)
	r.Post("/api/user/login", authHandler.Login)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))

		r.Post("/api/user/orders", ordersHandler.Upload)
		r.Get("/api/user/orders", ordersHandler.List)

		r.Get("/api/user/balance", balanceHandler.Get)

		r.Get("/api/user/withdrawals", withdrawalHandler.List)
		r.Post("/api/user/balance/withdraw", withdrawalHandler.Withdraw)
	})

	log.Printf("gophermart server running on %s", cfg.RunAddress)

	if err := http.ListenAndServe(cfg.RunAddress, r); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}

}
