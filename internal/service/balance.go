package service

import "context"

type Balance struct {
	Current   float64
	Withdrawn float64
}

type AccrualTotalRepository interface {
	GetUserAccrualTotal(ctx context.Context, userID int64) (float64, error)
}

type WithdrawnTotalRepository interface {
	GetWithdrawnTotal(ctx context.Context, userID int64) (float64, error)
}

type BalanceService struct {
	orders      AccrualTotalRepository
	withdrawals WithdrawnTotalRepository
}

func NewBalanceService(orders AccrualTotalRepository, withdrawals WithdrawnTotalRepository) *BalanceService {
	return &BalanceService{
		orders:      orders,
		withdrawals: withdrawals,
	}
}

func (s *BalanceService) Get(ctx context.Context, userID int64) (Balance, error) {
	accruals, err := s.orders.GetUserAccrualTotal(ctx, userID)
	if err != nil {
		return Balance{}, err
	}

	withdrawn, err := s.withdrawals.GetWithdrawnTotal(ctx, userID)
	if err != nil {
		return Balance{}, err
	}

	return Balance{
		Current:   accruals - withdrawn,
		Withdrawn: withdrawn,
	}, nil
}
