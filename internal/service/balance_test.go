package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAccrualRepo struct {
	total float64
	err   error
}

func (f fakeAccrualRepo) GetUserAccrualTotal(ctx context.Context, userID int64) (float64, error) {
	return f.total, f.err
}

type fakeWithdrawnRepo struct {
	total float64
	err   error
}

func (f fakeWithdrawnRepo) GetWithdrawnTotal(ctx context.Context, userID int64) (float64, error) {
	return f.total, f.err
}

func TestBalanceService_Get(t *testing.T) {
	svc := NewBalanceService(
		fakeAccrualRepo{total: 1000},
		fakeWithdrawnRepo{total: 250},
	)

	balance, err := svc.Get(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, 750.0, balance.Current)
	assert.Equal(t, 250.0, balance.Withdrawn)
}
