package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi runtime yang dibaca dari environment.
type Config struct {
	DatabaseURL string
	Port        string
	AppEnv      string

	JWTSecret          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	CORSAllowedOrigins []string

	UploadDir        string
	GotenbergURL     string
	GotenbergTimeout time.Duration
	MaxRequestBytes  int64
	RateLimitLogin   int
	RateLimitRefresh int
	RateLimitWindow  time.Duration

	HolidaySyncURL      string
	HolidaySyncInterval time.Duration
	HolidaySyncTimeout  time.Duration
}

func Load() (*Config, error) {
	for _, path := range []string{".env", "../.env"} {
		if err := godotenv.Load(path); err == nil {
			break
		}
	}

	cfg := &Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		Port:               envDefault("PORT", "8080"),
		AppEnv:             envDefault("APP_ENV", "development"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		AccessTokenTTL:     envDuration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTokenTTL:    envDuration("REFRESH_TOKEN_TTL", 14*24*time.Hour),
		CORSAllowedOrigins: envList("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"),
		UploadDir:          envDefault("UPLOAD_DIR", "uploads"),
		GotenbergURL:       strings.TrimRight(os.Getenv("GOTENBERG_URL"), "/"),
		GotenbergTimeout:   envDuration("GOTENBERG_TIMEOUT", 30*time.Second),
		MaxRequestBytes:    envInt64("MAX_REQUEST_BYTES", 32<<20),
		RateLimitLogin:     envInt("RATE_LIMIT_LOGIN", 10),
		RateLimitRefresh:   envInt("RATE_LIMIT_REFRESH", 30),
		RateLimitWindow:    envDuration("RATE_LIMIT_WINDOW", time.Minute),

		HolidaySyncURL:      strings.TrimSpace(os.Getenv("HOLIDAY_SYNC_URL")),
		HolidaySyncInterval: envDuration("HOLIDAY_SYNC_INTERVAL", 720*time.Hour),
		HolidaySyncTimeout:  envDuration("HOLIDAY_SYNC_TIMEOUT", 15*time.Second),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	var missing []string
	if c.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if c.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if len(missing) > 0 {
		return fmt.Errorf("environment variable wajib belum di-set: %s", strings.Join(missing, ", "))
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET terlalu pendek (%d karakter), minimal 32 karakter", len(c.JWTSecret))
	}
	if len(c.CORSAllowedOrigins) == 0 {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS minimal berisi satu origin")
	}
	return nil
}

func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

func envDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envList(key, fallback string) []string {
	raw := envDefault(key, fallback)
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func envInt64(key string, fallback int64) int64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
