package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/SatzhanDev/gophermart/internal/models"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, number string, userID int64) error {
	var existingUserID int64

	err := r.db.QueryRowContext(
		ctx,
		`SELECT user_id FROM orders WHERE number = $1`,
		number,
	).Scan(&existingUserID)

	if err == nil {
		if existingUserID == userID {
			return ErrOrderAlreadyExists
		}
		return ErrOrderOwnedByAnotherUser
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	_, err = r.db.ExecContext(
		ctx,
		`INSERT INTO orders (number, user_id, status)
		VALUES($1, $2, 'NEW')`,
		number,
		userID,
	)
	return err
}

func (r *OrderRepository) GetByUser(ctx context.Context, userID int64) ([]models.Order, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT number, status, accrual, uploaded_at
		FROM orders
		WHERE user_id = $1
		ORDER BY uploaded_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var o models.Order
		var accrual sql.NullFloat64

		if err := rows.Scan(&o.Number, &o.Status, &accrual, &o.UploadedAt); err != nil {
			return nil, err
		}
		if accrual.Valid {
			o.Accrual = &accrual.Float64
		}
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *OrderRepository) GetPending(ctx context.Context, limit int) ([]models.Order, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT number, user_id, status, accrual, uploaded_at
		FROM orders
		WHERE status IN('NEW', 'PROCESSING')
		ORDER BY uploaded_at ASC
		LIMIT $1`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var o models.Order
		var accrual sql.NullFloat64

		if err := rows.Scan(
			&o.Number,
			&o.UserID,
			&o.Status,
			&accrual,
			&o.UploadedAt,
		); err != nil {
			return nil, err
		}

		if accrual.Valid {
			o.Accrual = &accrual.Float64
		}

		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil

}

func (r *OrderRepository) UpdateAccrualStatus(ctx context.Context, number string, status string, accrual *float64) error {
	_, err := r.db.ExecContext(
		ctx,
		`UPDATE orders
		SET status = $2,
			accrual = $3,
			updated_at = NOW()
		WHERE number = $1
		`, number, status, accrual,
	)
	return err
}

func (r *OrderRepository) GetUserAccrualTotal(ctx context.Context, userID int64) (float64, error) {
	var total sql.NullFloat64

	err := r.db.QueryRowContext(
		ctx,
		`SELECT COALESCE(SUM(accrual), 0)
		FROM orders
		WHERE user_id = $1
		AND status = 'PROCESSED'
		`, userID).Scan(&total)

	if err != nil {
		return 0, err
	}

	if !total.Valid {
		return 0, nil
	}

	return total.Float64, nil
}
