package postgres

import (
	"context"
	"database/sql"

	"github.com/SatzhanDev/gophermart/internal/models"
)

type WithdrawalRepository struct {
	db *sql.DB
}

func NewWithdrawalRepository(db *sql.DB) *WithdrawalRepository {
	return &WithdrawalRepository{db: db}
}

func (r *WithdrawalRepository) Create(
	ctx context.Context,
	userID int64,
	order string,
	amount float64,
) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO withdrawals (user_id, order_number, amount)
		VALUES ($1, $2, $3)`, userID, order, amount,
	)
	return err
}

func (r *WithdrawalRepository) ListByUser(ctx context.Context, userID int64) ([]models.Withdrawal, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`
		SELECT id, user_id, order_number, amount, processed_at
		FROM withdrawals
		WHERE user_id = $1
		ORDER BY processed_at DESC
		`, userID,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var withdrawals []models.Withdrawal

	for rows.Next() {
		var w models.Withdrawal

		if err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.OrderNumber,
			&w.Amount,
			&w.ProcessedAt,
		); err != nil {
			return nil, err
		}
		withdrawals = append(withdrawals, w)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return withdrawals, nil
}

func (r *WithdrawalRepository) GetWithdrawnTotal(ctx context.Context, userID int64) (float64, error) {
	var total float64

	err := r.db.QueryRowContext(ctx,
		`
	SELECT COALESCE(SUM(amount), 0)
	FROM withdrawals
	WHERE user_id = $1
	`, userID).Scan(&total)

	if err != nil {
		return 0, err
	}

	return total, nil
}
