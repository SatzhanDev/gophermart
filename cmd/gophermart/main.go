package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SatzhanDev/gophermart/internal/accrual"
	"github.com/SatzhanDev/gophermart/internal/config"
	"github.com/SatzhanDev/gophermart/internal/handler"
	"github.com/SatzhanDev/gophermart/internal/logger"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
	"github.com/SatzhanDev/gophermart/internal/service"
	"github.com/SatzhanDev/gophermart/middleware"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"go.uber.org/zap"
)

const (
	defaultMaxOpenConns    = 10
	defaultMaxIdleConns    = 5
	defaultConnMaxLifetime = 5 * time.Minute
	migrationsPath         = "./migrations"
)

func main() {
	zaplogger, err := logger.New()
	if err != nil {
		panic(err)
	}
	defer zaplogger.Sync()

	cfg := config.Parse()

	if cfg.DatabaseURI == "" {
		zaplogger.Fatal("DATABASE_URI or -d is required")
	}

	db, err := postgres.NewDB(postgres.Config{
		DSN:             cfg.DatabaseURI,
		MaxOpenConns:    defaultMaxOpenConns,
		MaxIdleConns:    defaultMaxIdleConns,
		ConnMaxLifetime: defaultConnMaxLifetime,
	})

	if err != nil {
		zaplogger.Fatal("connect to database error", zap.Error(err))
	}

	defer db.Close()

	if err := postgres.RunMigrations(db, migrationsPath); err != nil {
		zaplogger.Fatal("run migration error", zap.Error(err))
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
	withdrawalHandler := handler.NewWithdrawalHandler(withdrawalService, zaplogger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if cfg.AccuralSystemAddress != "" {
		accrualClient := accrual.NewClient(cfg.AccuralSystemAddress)
		accrualProcessor := service.NewAccrualProcessor(orderRepo, accrualClient, zaplogger)
		accrualProcessor.Start(ctx, time.Second)
	}

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8082"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "Content-Encoding"},
		ExposedHeaders:   []string{"Authorization"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.Recovery(zaplogger))
	r.Use(middleware.Logger(zaplogger))

	r.Use(middleware.GzipRequest)
	r.Use(chimiddleware.Compress(5))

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

	srv := &http.Server{
		Addr:    cfg.RunAddress,
		Handler: r,
	}

	go func() {
		zaplogger.Info(
			"gophermart serv running",
			zap.String("address", cfg.RunAddress),
		)

		if err := srv.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			zaplogger.Fatal("Server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-quit

	zaplogger.Info("shutdown signal received")

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		zaplogger.Error("server shutdown error", zap.Error(err))
	}

	zaplogger.Info("server stoped")
}
