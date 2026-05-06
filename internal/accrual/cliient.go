package accrual

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

var (
	ErrOrderNotRegistered = errors.New("order not registered in accrual")
	ErrTooManyRequests    = errors.New("too many requests")
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type OrderInfo struct {
	Order   string   `json:"order"`
	Status  string   `json:"status"`
	Accrual *float64 `json:"accrual,omitempty"`
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *Client) GetOrder(ctx context.Context, number string) (OrderInfo, time.Duration, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/api/orders/"+number,
		nil,
	)
	if err != nil {
		return OrderInfo{}, 0, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return OrderInfo{}, 0, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var info OrderInfo
		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			return OrderInfo{}, 0, err
		}
		return info, 0, nil
	case http.StatusNoContent:
		return OrderInfo{}, 0, ErrOrderNotRegistered
	case http.StatusTooManyRequests:
		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		return OrderInfo{}, retryAfter, ErrTooManyRequests
	default:
		return OrderInfo{}, 0, fmt.Errorf("unexpected accrual status: %d", resp.StatusCode)
	}
}

func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return time.Second
	}

	return time.Duration(seconds) * time.Second
}
