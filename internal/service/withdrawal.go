package service

import (
	"context"

	"github.com/SatzhanDev/gophermart/internal/models"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
)

type WithdrawalRepository interface {
	Create(ctx context.Context, userID int64, order string, amount float64) error
	ListByUser(ctx context.Context, userID int64) ([]models.Withdrawal, error)
}

type WithdrawalBalanceService interface {
	Get(ctx context.Context, userID int64) (Balance, error)
}

type WithdrawalService struct {
	withdrawals WithdrawalRepository
	balance     WithdrawalBalanceService
}

func NewWithdrawalService(withdrawals WithdrawalRepository, balance WithdrawalBalanceService) *WithdrawalService {
	return &WithdrawalService{
		withdrawals: withdrawals,
		balance:     balance,
	}
}

func (s *WithdrawalService) Withdraw(ctx context.Context, userID int64, order string, amount float64) error {
	if order == "" || amount <= 0 {
		return ErrInvalidWithdrawRequest
	}

	if !IsValidLuhn(order) {
		return ErrInvalidWithdrawRequest
	}

	balance, err := s.balance.Get(ctx, userID)
	if err != nil {
		return err
	}

	if balance.Current < amount {
		return postgres.ErrInsufficientFunds
	}

	return s.withdrawals.Create(ctx, userID, order, amount)
}

func (s *WithdrawalService) List(ctx context.Context, userID int64) ([]models.Withdrawal, error) {
	return s.withdrawals.ListByUser(ctx, userID)
}
