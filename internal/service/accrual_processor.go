package service

import (
	"context"
	"errors"
	"time"

	"github.com/SatzhanDev/gophermart/internal/accrual"
	"github.com/SatzhanDev/gophermart/internal/models"
	"go.uber.org/zap"
)

const (
	defaultPendingLimit = 10
)

type PendingOrderRepository interface {
	GetPending(ctx context.Context, limit int) ([]models.Order, error)
	UpdateAccrualStatus(ctx context.Context, number string, status string, accrual *float64) error
}

type AccrualClient interface {
	GetOrder(ctx context.Context, number string) (accrual.OrderInfo, time.Duration, error)
}

type AccrualProcessor struct {
	orders  PendingOrderRepository
	accrual AccrualClient
	logger  *zap.Logger
}

func NewAccrualProcessor(orders PendingOrderRepository, accrual AccrualClient, logger *zap.Logger) *AccrualProcessor {
	return &AccrualProcessor{
		orders:  orders,
		accrual: accrual,
		logger:  logger,
	}
}

func (p *AccrualProcessor) Start(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				p.process(ctx)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (p *AccrualProcessor) process(ctx context.Context) {

	orders, err := p.orders.GetPending(ctx, defaultPendingLimit)
	if err != nil {
		p.logger.Error(
			"get pending orders failed",
			zap.Error(err),
		)
		return
	}

	for _, order := range orders {

		info, retryAfter, err := p.accrual.GetOrder(ctx, order.Number)
		if err != nil {

			switch {
			case errors.Is(err, accrual.ErrOrderNotRegistered):
				continue
			case errors.Is(err, accrual.ErrTooManyRequests):
				p.logger.Warn(
					"accrual rate limited",
					zap.Duration("retry_after", retryAfter),
				)
				time.Sleep(retryAfter)
				return
			default:
				p.logger.Error(
					"get accrual order failed",
					zap.String("order", order.Number),
					zap.Error(err),
				)
				continue
			}
		}

		status := mapAccrualStatus(info.Status)

		if err := p.orders.UpdateAccrualStatus(ctx, order.Number, status, info.Accrual); err != nil {
			p.logger.Error(
				"update accrual status failed",
				zap.String("order", order.Number),
				zap.String("status", status),
				zap.Error(err),
			)
			continue
		}

	}
}

func mapAccrualStatus(status string) string {
	switch status {
	case "REGISTERED", "PROCESSING":
		return "PROCESSING"
	case "INVALID":
		return "INVALID"
	case "PROCESSED":
		return "PROCESSED"
	default:
		return "PROCESSING"
	}
}
