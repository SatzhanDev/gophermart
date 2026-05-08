package postgres

import "errors"

var (
	ErrInsufficientFunds       = errors.New("insufficient funds")
	ErrOrderAlreadyExists      = errors.New("order already exists")
	ErrOrderOwnedByAnotherUser = errors.New("order owned by another user")
	ErrLoginAlreadyExists      = errors.New("login already exists")
	ErrUserNotFound            = errors.New("user not found")
)
