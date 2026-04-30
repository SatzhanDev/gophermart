package postgres

import (
	"context"
	"database/sql"
	"errors"
)

var ErrOrderAlreadyExists = errors.New("order already exists")
var ErrOrderOwnedByAnotherUser = errors.New("order owned by another user")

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
