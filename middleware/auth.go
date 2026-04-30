package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/SatzhanDev/gophermart/internal/auth"
)

type contextKey string

const userIDKey contextKey = "userID"

func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := extractToken(r)
			if tokenString == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			userID, err := auth.ParseToken(tokenString, secret)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userId, ok := ctx.Value(userIDKey).(int64)
	return userId, ok
}

func extractToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if strings.HasPrefix(header, "Bearer") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	cookie, err := r.Cookie("Authorization")
	if err == nil && strings.HasPrefix(cookie.Value, "Bearer") {
		return strings.TrimSpace(strings.TrimPrefix(cookie.Value, "Bearer "))
	}
	return ""
}
