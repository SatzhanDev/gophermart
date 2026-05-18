package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SatzhanDev/gophermart/internal/auth"
	"github.com/SatzhanDev/gophermart/internal/models"
	"github.com/SatzhanDev/gophermart/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeWithdrawalService struct {
	withdrawErr error

	called bool
	userID int64
	order  string
	amount float64

	listResult []models.Withdrawal
	listErr    error
}

func (f *fakeWithdrawalService) Withdraw(ctx context.Context, userID int64, order string, amount float64) error {
	f.called = true
	f.userID = userID
	f.order = order
	f.amount = amount
	return f.withdrawErr
}

func (f *fakeWithdrawalService) List(ctx context.Context, userID int64) ([]models.Withdrawal, error) {
	return f.listResult, f.listErr
}

func TestWithdrawalHandler_Withdraw_Success(t *testing.T) {
	const secret = "test-secret"

	token, err := auth.GenerateToken(10, secret)
	require.NoError(t, err)

	svc := &fakeWithdrawalService{}
	h := NewWithdrawalHandler(svc, zap.NewNop())

	r := chi.NewRouter()
	r.Use(middleware.Auth(secret))
	r.Post("/api/user/balance/withdraw", h.Withdraw)

	body := bytes.NewBufferString(`{"order":"79927398713","sum":100}`)

	req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.True(t, svc.called)
	assert.Equal(t, int64(10), svc.userID)
	assert.Equal(t, "79927398713", svc.order)
	assert.Equal(t, 100.0, svc.amount)
}

func TestWithdrawalHandler_List_NoContent(t *testing.T) {
	const secret = "test-secret"

	token, err := auth.GenerateToken(10, secret)
	require.NoError(t, err)

	svc := &fakeWithdrawalService{
		listResult: []models.Withdrawal{},
	}

	h := NewWithdrawalHandler(svc, zap.NewNop())

	r := chi.NewRouter()
	r.Use(middleware.Auth(secret))
	r.Get("/api/user/withdrawals", h.List)

	req := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)
}
