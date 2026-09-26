package main

import (
	"context"
	"log"
	"os"
	"time"

	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/seeder"
)

// Entry point untuk seeder.
//
// Pemakaian:
//
//	go run cmd/seed/main.go
//	make seed-admin
//
// Environment variable yang dibaca:
//
//	DATABASE_URL              - wajib (via .env)
//	BOOTSTRAP_ADMIN_NIP       - opsional (fallback: 196812251998031004)
//	BOOTSTRAP_ADMIN_NAMA      - opsional (fallback: Iwan Fitriady, SH, MH)
//	BOOTSTRAP_ADMIN_PASSWORD  - opsional di dev, WAJIB di production
//	APP_ENV                   - "production" | "development" (default: development)
//
// Seeder idempotent: kalau sudah ada admin, tidak melakukan apa-apa.
func main() {
	// ─── 1. Load config ───
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("FATAL: gagal load config: %v", err)
	}
	log.Printf("✓ Config loaded (env=%s)", cfg.AppEnv)

	// ─── 2. Connect DB ───
	dbPool := config.ConnectDB(cfg.DatabaseURL)
	defer dbPool.Close()
	log.Println("✓ Database connected")

	// ─── 3. Context dengan timeout ───
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// ─── 4. Jalankan seeder ───
	log.Println("→ Menjalankan seeder admin bootstrap...")
	if err := seeder.SeedAdminBootstrap(ctx, dbPool, cfg.AppEnv); err != nil {
		log.Fatalf("FATAL: seeder gagal: %v", err)
	}

	log.Println("✓ Seeder selesai. Keluar.")
	_ = os.Stdout.Sync()
}
