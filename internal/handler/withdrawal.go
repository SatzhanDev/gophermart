package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/SatzhanDev/gophermart/internal/handler/dto"
	"github.com/SatzhanDev/gophermart/internal/models"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
	"github.com/SatzhanDev/gophermart/internal/service"
	"github.com/SatzhanDev/gophermart/middleware"
)

type WithdrawalService interface {
	Withdraw(ctx context.Context, userID int64, order string, amount float64) error
	List(ctx context.Context, userID int64) ([]models.Withdrawal, error)
}

type WithdrawalHandler struct {
	svc WithdrawalService
}

func NewWithdrawalHandler(svc WithdrawalService) *WithdrawalHandler {
	return &WithdrawalHandler{svc: svc}
}

func (h *WithdrawalHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var req dto.WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := h.svc.Withdraw(r.Context(), userID, req.Order, req.Sum)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidWithdrawRequest):
			w.WriteHeader(http.StatusUnprocessableEntity)
		case errors.Is(err, postgres.ErrInsufficientFunds):
			w.WriteHeader(http.StatusPaymentRequired)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WithdrawalHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	withdrawals, err := h.svc.List(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if len(withdrawals) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	resp := make([]dto.WithdrawalResponse, 0, len(withdrawals))
	for _, withdrawal := range withdrawals {
		resp = append(resp, dto.WithdrawalResponse{
			Order:       withdrawal.OrderNumber,
			Sum:         withdrawal.Amount,
			ProcessedAt: withdrawal.ProcessedAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("encode response error: %v", err)
	}
}
