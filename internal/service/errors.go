package service

import "errors"

var (
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrInvalidOrderNumber     = errors.New("invalid order number")
	ErrInvalidWithdrawRequest = errors.New("invalid withdraw request")
)
