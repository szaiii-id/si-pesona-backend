package token_test

import (
	"os"
	"testing"

	"si-pesona-backend/internal/utils/token"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupEnv(t *testing.T) {
	t.Helper()
	os.Setenv("JWT_SECRET", "test-secret-minimal-32-karakter-panjang")
	os.Setenv("JWT_EXPIRY_HOURS", "24")
}

func TestGenerateToken(t *testing.T) {
	setupEnv(t)

	t.Run("Happy Path - Token berhasil dibuat", func(t *testing.T) {
		tokenStr, err := token.GenerateToken(1, "199001012015011001", "admin")

		require.NoError(t, err)
		assert.NotEmpty(t, tokenStr)
		// JWT punya 3 bagian dipisah titik
		assert.Equal(t, 2, countDots(tokenStr))
	})

	t.Run("Error - JWT_SECRET tidak di-set", func(t *testing.T) {
		os.Unsetenv("JWT_SECRET")
		defer setupEnv(t)

		_, err := token.GenerateToken(1, "111", "admin")
		assert.Error(t, err)
		assert.ErrorIs(t, err, token.ErrMissingSecret)
	})
}

func TestValidateToken(t *testing.T) {
	setupEnv(t)

	t.Run("Happy Path - Token valid", func(t *testing.T) {
		tokenStr, _ := token.GenerateToken(1, "199001012015011001", "admin")

		claims, err := token.ValidateToken(tokenStr)

		require.NoError(t, err)
		require.NotNil(t, claims)
		assert.Equal(t, 1, claims.UserID)
		assert.Equal(t, "199001012015011001", claims.NIP)
		assert.Equal(t, "admin", claims.Role)
	})

	t.Run("Error - Token ngawur", func(t *testing.T) {
		_, err := token.ValidateToken("token-ngawur-123")

		assert.Error(t, err)
		assert.ErrorIs(t, err, token.ErrInvalidToken)
	})

	t.Run("Error - Token kosong", func(t *testing.T) {
		_, err := token.ValidateToken("")

		assert.Error(t, err)
	})

	t.Run("Error - Token dengan secret berbeda", func(t *testing.T) {
		// Generate dengan secret A
		tokenStr, _ := token.GenerateToken(1, "111", "admin")

		// Ubah secret
		os.Setenv("JWT_SECRET", "secret-yang-berbeda-panjang-32-karakter")
		defer setupEnv(t)

		_, err := token.ValidateToken(tokenStr)
		assert.Error(t, err)
		assert.ErrorIs(t, err, token.ErrInvalidToken)
	})
}

func countDots(s string) int {
	count := 0
	for _, c := range s {
		if c == '.' {
			count++
		}
	}
	return count
}
