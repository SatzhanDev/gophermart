package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

var ErrLoginAlreadyExists = errors.New("login already exists")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, login string, passwordHash string) (int64, error) {
	var userID int64

	err := r.db.QueryRowContext(
		ctx,
		`INSERT INTO users (login, password_hash)
		VALUES($1, $2)
		RETURNING id`,
		login,
		passwordHash,
	).Scan(&userID)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return 0, ErrLoginAlreadyExists
		}
		return 0, err
	}

	return userID, nil
}
