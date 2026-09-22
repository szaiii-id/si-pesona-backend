package hash_test

import (
	"strings"
	"testing"

	"si-pesona-backend/internal/utils/hash"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword(t *testing.T) {
	t.Run("Happy Path - Hash berhasil", func(t *testing.T) {
		hashed, err := hash.HashPassword("rahasia123")

		require.NoError(t, err)
		assert.NotEmpty(t, hashed)
		assert.NotEqual(t, "rahasia123", hashed)
		assert.True(t, strings.HasPrefix(hashed, "$2a$"), "harus bcrypt hash")
	})

	t.Run("Hash konsisten panjangnya", func(t *testing.T) {
		hashed, _ := hash.HashPassword("rahasia123")
		// bcrypt selalu 60 karakter
		assert.Len(t, hashed, 60)
	})

	t.Run("Hash berbeda untuk password sama (karena salt)", func(t *testing.T) {
		h1, _ := hash.HashPassword("rahasia123")
		h2, _ := hash.HashPassword("rahasia123")
		// bcrypt pakai salt random → hash selalu beda
		assert.NotEqual(t, h1, h2)
	})
}

func TestCheckPassword(t *testing.T) {
	hashed, _ := hash.HashPassword("rahasia123")

	t.Run("Happy Path - Password cocok", func(t *testing.T) {
		assert.True(t, hash.CheckPassword("rahasia123", hashed))
	})

	t.Run("Negative Path - Password salah", func(t *testing.T) {
		assert.False(t, hash.CheckPassword("salah", hashed))
	})

	t.Run("Negative Path - Hash invalid", func(t *testing.T) {
		assert.False(t, hash.CheckPassword("rahasia123", "bukan-hash-valid"))
	})

	t.Run("Boundary - Password kosong", func(t *testing.T) {
		assert.False(t, hash.CheckPassword("", hashed))
	})

	t.Run("Boundary - Hash kosong", func(t *testing.T) {
		assert.False(t, hash.CheckPassword("rahasia123", ""))
	})
}
