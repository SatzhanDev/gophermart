package handler

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
	"github.com/SatzhanDev/gophermart/internal/service"
	"github.com/SatzhanDev/gophermart/middleware"
)

type OrderService interface {
	Upload(ctx context.Context, number string, userID int64) error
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
