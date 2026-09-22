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
// Config menampung semua env variable yang dibutuhkan aplikasi.
// Nilai diambil dari environment (os.Getenv), TIDAK di-hardcode.
type Config struct {
	DatabaseURL    string
	Port           string
	JWTSecret      string
	JWTExpiryHours string
}

// ==========================================
// LOAD: BACA ENV + VALIDASI
// ==========================================
// Load membaca semua env variable yang dibutuhkan dan validasi yang wajib.
//
// Alur:
//
//  1. Coba load file .env (opsional)
//     - Lokal : file .env ada → di-load
//     - CI    : file .env tidak ada → skip (env dari workflow)
//     - Prod  : file .env tidak ada → skip (env dari systemd/docker)
//
//  2. Baca semua env via os.Getenv()
//
//  3. Validasi env yang wajib (fail-fast)
func Load() (*Config, error) {
	// ==========================================
	// 1. Coba load .env (silent kalau tidak ada)
	// ==========================================
	// godotenv.Load tidak error kalau file tidak ada? SALAH.
	// Dia return error, tapi kita abaikan supaya CI tetap jalan.
	//
	// Path relatif: karena `go run cmd/api/main.go` dijalankan dari
	// folder `backend/`, dan `.env` ada di root project,
	// path-nya adalah `../.env`.
	_ = godotenv.Load("../.env")
	// Alternatif: coba juga di lokasi umum (opsional)
	// _ = godotenv.Load(".env")

	// ==========================================
	// 2. Baca env
	// ==========================================
	cfg := &Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		Port:           os.Getenv("PORT"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTExpiryHours: os.Getenv("JWT_EXPIRY_HOURS"),
	}

	// Default untuk yang opsional
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.JWTExpiryHours == "" {
		cfg.JWTExpiryHours = "24"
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

	// JWT_SECRET minimal 32 karakter (best practice)
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf(
			"JWT_SECRET terlalu pendek (%d karakter), minimal 32 karakter",
			len(c.JWTSecret),
		)
	}

	return nil
}
