package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndParseToken(t *testing.T) {
	const (
		userID int64  = 42
		secret string = "test-secret"
	)

	token, err := GenerateToken(userID, secret)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	parseUserID, err := ParseToken(token, secret)
	require.NoError(t, err)
	assert.Equal(t, userID, parseUserID)
}

func TestParseTokenWrongSecret(t *testing.T) {

	token, err := GenerateToken(42, "correct-secret")
	require.NoError(t, err)
	_, err = ParseToken(token, "wrong-secret")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidToken)

}

func TestParseTokenInvalidToken(t *testing.T) {

	_, err := ParseToken("invalid-token", "test-secret")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidToken)

}
