package service

import (
	"context"
	"testing"

	"github.com/SatzhanDev/gophermart/internal/models"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeWithdrawalRepo struct {
	createdUserID int64
	createdOrder  string
	createdAmount float64
	createCalled  bool
}

func (f *fakeWithdrawalRepo) Create(ctx context.Context, userID int64, order string, amount float64) error {
	f.createCalled = true
	f.createdUserID = userID
	f.createdOrder = order
	f.createdAmount = amount
	return nil
}

func (f *fakeWithdrawalRepo) ListByUser(ctx context.Context, userID int64) ([]models.Withdrawal, error) {
	return nil, nil
}

type fakeBalanceService struct {
	balance Balance
	err     error
}

func (f fakeBalanceService) Get(ctx context.Context, userID int64) (Balance, error) {
	return f.balance, f.err
}

func TestWithdrawalService_Withdraw_Success(t *testing.T) {
	repo := &fakeWithdrawalRepo{}

	svc := NewWithdrawalService(
		repo, fakeBalanceService{
			balance: Balance{
				Current:   500,
				Withdrawn: 0,
			},
		},
	)

	err := svc.Withdraw(context.Background(), 1, "79927398713", 100)

	require.NoError(t, err)
	assert.True(t, repo.createCalled)
	assert.Equal(t, int64(1), repo.createdUserID)
	assert.Equal(t, "79927398713", repo.createdOrder)
	assert.Equal(t, 100.0, repo.createdAmount)
}

func TestWithdrawalService_Withdraw_InvalidOrderNumber(t *testing.T) {
	repo := &fakeWithdrawalRepo{}

	svc := NewWithdrawalService(
		repo,
		fakeBalanceService{
			balance: Balance{Current: 500},
		},
	)

	err := svc.Withdraw(context.Background(), 1, "abc", 100)

	require.Error(t, err)
	assert.Error(t, err, ErrInvalidWithdrawRequest)
	assert.False(t, repo.createCalled)
}

func TestWithdrawalService_Withdraw_InsufficientFunds(t *testing.T) {

	repo := &fakeWithdrawalRepo{}
	svc := NewWithdrawalService(
		repo,
		fakeBalanceService{
			balance: Balance{
				Current:   50,
				Withdrawn: 0,
			},
		},
	)
	err := svc.Withdraw(context.Background(), 1, "79927398713", 100)
	require.Error(t, err)
	assert.ErrorIs(t, err, postgres.ErrInsufficientFunds)
	assert.False(t, repo.createCalled)

}

func TestWithdrawalService_Withdraw_InvalidAmount(t *testing.T) {

	repo := &fakeWithdrawalRepo{}
	svc := NewWithdrawalService(
		repo,
		fakeBalanceService{
			balance: Balance{Current: 500},
		},
	)
	err := svc.Withdraw(context.Background(), 1, "79927398713", 0)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidWithdrawRequest)
	assert.False(t, repo.createCalled)

}
