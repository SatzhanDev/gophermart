package service

import (
	"context"
	"errors"
	"strings"

	"github.com/SatzhanDev/gophermart/internal/models"
)

var ErrInvalidOrderNumber error = errors.New("invalid order number")

type OrderRepository interface {
	Create(ctx context.Context, number string, userID int64) error
	GetByUser(ctx context.Context, userID int64) ([]models.Order, error)
}

type OrdeService struct {
	repo OrderRepository
}

func NewOrderService(repo OrderRepository) *OrdeService {
	return &OrdeService{repo: repo}
}

func (s *OrdeService) Upload(ctx context.Context, number string, userID int64) error {
	number = strings.TrimSpace(number)

	if !IsValidLuhn(number) {
		return ErrInvalidOrderNumber
	}

	return s.repo.Create(ctx, number, userID)
}

func (s *OrdeService) List(ctx context.Context, userID int64) ([]models.Order, error) {
	return s.repo.GetByUser(ctx, userID)
}
