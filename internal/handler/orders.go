package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/SatzhanDev/gophermart/internal/handler/dto"
	"github.com/SatzhanDev/gophermart/internal/models"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
	"github.com/SatzhanDev/gophermart/internal/service"
	"github.com/SatzhanDev/gophermart/middleware"
)

type OrderService interface {
	Upload(ctx context.Context, number string, userID int64) error
	List(ctx context.Context, userID int64) ([]models.Order, error)
}

type OrdersHandler struct {
	svc OrderService
}

func NewOrdersHandler(svc OrderService) *OrdersHandler {
	return &OrdersHandler{svc: svc}
}

func (h *OrdersHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	body, _ := io.ReadAll(r.Body)
	number := string(body)

	err := h.svc.Upload(r.Context(), number, userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidOrderNumber):
			w.WriteHeader(http.StatusUnprocessableEntity)
		case errors.Is(err, postgres.ErrOrderAlreadyExists):
			w.WriteHeader(http.StatusOK)
		case errors.Is(err, postgres.ErrOrderOwnedByAnotherUser):
			w.WriteHeader(http.StatusConflict)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *OrdersHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	orders, err := h.svc.List(r.Context(), userID)
	if err != nil {
		log.Printf("list orders error: %v, userID=%d", err, userID)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if len(orders) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	resp := make([]dto.OrderResponse, 0, len(orders))

	for _, o := range orders {
		resp = append(resp, dto.OrderResponse{
			Number:     o.Number,
			Status:     o.Status,
			Accrual:    o.Accrual,
			UploadedAt: o.UploadedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

}
