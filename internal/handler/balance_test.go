package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SatzhanDev/gophermart/internal/auth"
	"github.com/SatzhanDev/gophermart/internal/service"
	"github.com/SatzhanDev/gophermart/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/assert"
	"github.com/stretchr/testify/require"
)

type fakeBalanceService struct {
	balance service.Balance
	err     error
}

func (f fakeBalanceService) Get(ctx context.Context, userID int64) (service.Balance, error) {
	return f.balance, f.err
}

func TestBalanceHandler_Get(t *testing.T) {
	const secret = "test-secret"

	token, err := auth.GenerateToken(1, secret)
	require.NoError(t, err)

	h := NewBalanceHandler(fakeBalanceService{
		balance: service.Balance{
			Current:   400,
			Withdrawn: 100,
		},
	})

	r := chi.NewRouter()
	r.Use(middleware.Auth(secret))
	r.Get("/api/user/balance", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]float64
	err = json.NewDecoder(rr.Body).Decode(&resp)
	require.NoError(t, err)

	assert.Equal(t, 400.0, resp["current"])
	assert.Equal(t, 100.0, resp["withdrawn"])
}

func TestBalanceHandler_Get_Unauthorized(t *testing.T) {

	h := NewBalanceHandler(fakeBalanceService{})
	r := chi.NewRouter()
	r.Use(middleware.Auth("test-secret"))
	r.Get("/api/user/balance", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)

}
