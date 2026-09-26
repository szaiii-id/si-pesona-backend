package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// ==========================================
// TIPE CONFIG
// ==========================================
type Config struct {
	DatabaseURL    string
	Port           string
	JWTSecret      string
	JWTExpiryHours string
	AppEnv         string // "development" | "production" | "test"
}

// ==========================================
// LOAD: BACA ENV + VALIDASI
// ==========================================
func Load() (*Config, error) {
	// ==========================================
	// 1. Coba load .env dari beberapa lokasi
	// ==========================================
	for _, path := range []string{".env", "../.env", "../../.env"} {
		if err := godotenv.Load(path); err == nil {
			break
		}
	}

	// ==========================================
	// 2. Baca env
	// ==========================================
	cfg := &Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		Port:           os.Getenv("PORT"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTExpiryHours: os.Getenv("JWT_EXPIRY_HOURS"),
		AppEnv:         os.Getenv("APP_ENV"),
	}

	// Default untuk yang opsional
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.JWTExpiryHours == "" {
		cfg.JWTExpiryHours = "24"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}

	// ==========================================
	// 3. Validasi env wajib
	// ==========================================
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// ==========================================
// VALIDATE: PASTIKAN ENV WAJIB ADA
// ==========================================
func (c *Config) validate() error {
	var missing []string

	if c.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if c.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}

	if len(missing) > 0 {
		return fmt.Errorf(
			"environment variable wajib belum di-set: %s",
			strings.Join(missing, ", "),
		)
	}

	if len(c.JWTSecret) < 32 {
		return fmt.Errorf(
			"JWT_SECRET terlalu pendek (%d karakter), minimal 32 karakter",
			len(c.JWTSecret),
		)
	}

	return nil
}
