package service

import (
	"context"
	"errors"
	"strings"
)

var ErrInvalidOrderNumber error = errors.New("invalid order number")

type OrderRepository interface {
	Create(ctx context.Context, number string, userID int64) error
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
