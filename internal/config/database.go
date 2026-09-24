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
	poolConfig.MaxConns = 25                       // Max koneksi
	poolConfig.MinConns = 5                        // Min standby
	poolConfig.MaxConnIdleTime = 15 * time.Minute  // Close idle >15min
	poolConfig.MaxConnLifetime = 1 * time.Hour     // Recycle >1h
	poolConfig.HealthCheckPeriod = 1 * time.Minute // Ping tiap 1min (NEW)

	// Timeout koneksi individual (NEW)
	poolConfig.ConnConfig.ConnectTimeout = 5 * time.Second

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

	// Log status pool (NEW — untuk monitoring)
	stat := pool.Stat()
	log.Printf("✓ PostgreSQL connected (max=%d, idle=%d, total=%d, acquired=%d)",
		stat.MaxConns(), stat.IdleConns(), stat.TotalConns(), stat.AcquiredConns())

	return pool
}
