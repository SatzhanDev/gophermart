package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/SatzhanDev/gophermart/internal/handler/dto"
	"github.com/SatzhanDev/gophermart/internal/service"
	"github.com/SatzhanDev/gophermart/middleware"
)

type BalanceService interface {
	Get(ctx context.Context, userID int64) (service.Balance, error)
}

type BalanceHandler struct {
	svc BalanceService
}

func NewBalanceHandler(svc BalanceService) *BalanceHandler {
	return &BalanceHandler{svc: svc}
}

func (h *BalanceHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	balance, err := h.svc.Get(r.Context(), userID)
	if err != nil {
		log.Printf("get balance error: %v, userID=%d", err, userID)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp := dto.BalanceResponse{
		Current:   balance.Current,
		Withdrawn: balance.Withdrawn,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
