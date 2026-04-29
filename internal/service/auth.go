package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/SatzhanDev/gophermart/internal/auth"
	"github.com/SatzhanDev/gophermart/internal/models"
	"github.com/SatzhanDev/gophermart/internal/repository/postgres"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type UserCreator interface {
	Create(ctx context.Context, login string, passwordHash string) (int64, error)
	FindByLogin(ctx context.Context, login string) (models.User, error)
}

type AuthService struct {
	users     UserCreator
	jwtSecret string
}

func NewAuthService(users UserCreator, jwtSecret string) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) Register(ctx context.Context, login string, password string) (string, error) {
	login = strings.TrimSpace(login)
	password = strings.TrimSpace(password)

	if login == "" || password == "" {
		return "", ErrInvalidCredentials
	}

	passwordHash := hashPassword(password)

	userID, err := s.users.Create(ctx, login, passwordHash)
	if err != nil {
		return "", err
	}

	return auth.GenerateToken(userID, s.jwtSecret)

}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func IsLoginAlreadyExists(err error) bool {
	return errors.Is(err, postgres.ErrLoginAlreadyExists)
}

func (s *AuthService) Login(ctx context.Context, login string, password string) (string, error) {
	login = strings.TrimSpace(login)
	password = strings.TrimSpace(password)

	if login == "" || password == "" {
		return "", ErrInvalidCredentials
	}

	user, err := s.users.FindByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if user.PasswordHash != hashPassword(password) {
		return "", ErrInvalidCredentials
	}

	return auth.GenerateToken(user.ID, s.jwtSecret)
}
