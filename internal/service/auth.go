package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type UserCreator interface {
	Create(ctx context.Context, login string, passwordHash string) (int64, error)
}

type AuthService struct {
	users UserCreator
}

func NewAuthService(users UserCreator) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) Register(ctx context.Context, login string, password string) (int64, error) {
	login = strings.TrimSpace(login)
	password = strings.TrimSpace(password)

	if login == "" || password == "" {
		return 0, ErrInvalidCredentials
	}

	passwordHash := hashPassword(password)

	userID, err := s.users.Create(ctx, login, passwordHash)
	if err != nil {
		return 0, err
	}

	return userID, nil

}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func IsLoginAlreadyExists(err error) bool {
	return errors.Is(err, postgres.ErrLoginAlreadyExists)
}
