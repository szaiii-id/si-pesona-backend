package token

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ==========================================
// 1. KONSTANTA
// ==========================================
const (
	// Default expiry kalau JWT_EXPIRY_HOURS tidak di-set di .env
	DefaultExpiryHours = 24

	// Environment variable keys
	envJWTSecret      = "JWT_SECRET"
	envJWTExpiryHours = "JWT_EXPIRY_HOURS"
)

// ==========================================
// 2. ERROR
// ==========================================
var (
	ErrInvalidToken  = errors.New("token tidak valid")
	ErrExpiredToken  = errors.New("token sudah kadaluarsa")
	ErrMissingSecret = errors.New("JWT_SECRET tidak di-set di environment")
)

// ==========================================
// 3. CLAIMS STRUCT
// ==========================================
// Claims adalah payload yang disimpan di dalam JWT.
// Field standar (exp, iat) disediakan oleh jwt.RegisteredClaims.
type Claims struct {
	UserID int    `json:"user_id"`
	NIP    string `json:"nip"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// ==========================================
// 4. HELPER: AMBIL SECRET
// ==========================================
func getSecret() ([]byte, error) {
	secret := os.Getenv(envJWTSecret)
	if secret == "" {
		return nil, ErrMissingSecret
	}
	return []byte(secret), nil
}

// ==========================================
// 5. HELPER: AMBIL EXPIRY
// ==========================================
func getExpiryDuration() time.Duration {
	hours := DefaultExpiryHours
	if v := os.Getenv(envJWTExpiryHours); v != "" {
		if parsed, err := time.ParseDuration(v + "h"); err == nil {
			hours = int(parsed.Hours())
		}
	}
	return time.Duration(hours) * time.Hour
}

// ==========================================
// 6. GENERATE TOKEN
// ==========================================
// GenerateToken membuat JWT baru untuk user.
// Return: token string + error.
func GenerateToken(userID int, nip, role string) (string, error) {
	secret, err := getSecret()
	if err != nil {
		return "", err
	}

	now := time.Now()
	expiresAt := now.Add(getExpiryDuration())

	claims := &Claims{
		UserID: userID,
		NIP:    nip,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			Issuer:    "si-pesona",
		},
	}

	// Buat token dengan algoritma HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Tanda tangani dengan secret
	signed, err := token.SignedString(secret)
	if err != nil {
		return "", err
	}

	return signed, nil
}

// ==========================================
// 7. VALIDATE TOKEN
// ==========================================
// ValidateToken memverifikasi signature JWT dan mengembalikan claims.
// Return: *Claims + error.
func ValidateToken(tokenString string) (*Claims, error) {
	secret, err := getSecret()
	if err != nil {
		return nil, err
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		// Pastikan algoritma yang dipakai adalah HMAC
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return secret, nil
	})

	if err != nil {
		// Cek apakah error karena expired
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
