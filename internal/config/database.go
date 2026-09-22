package config

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ConnectDB membuat koneksi ke PostgreSQL menggunakan URL yang diberikan.
// URL dipass dari config.Load() — tidak dibaca langsung dari env di sini.
func ConnectDB(databaseURL string) *pgxpool.Pool {
	// Parse config dari URL
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		log.Fatalf("Gagal parse konfigurasi database: %v", err)
	}

	// ==========================================
	// CONNECTION POOL SETTINGS (Best Practice)
	// ==========================================
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnIdleTime = 15 * time.Minute
	poolConfig.MaxConnLifetime = 1 * time.Hour

	// Context dengan timeout — cegah hang kalau DB down
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Buat pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("Gagal membuat connection pool: %v", err)
	}

	// Verifikasi koneksi hidup
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database tidak merespon: %v", err)
	}

	log.Println("✓ Successfully connected to PostgreSQL!")
	return pool
}
