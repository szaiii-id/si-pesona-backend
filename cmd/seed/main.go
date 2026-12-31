package main

import (
	"context"
	"log"
	"os"
	"time"

	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/seeder"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Entry point untuk seeder.
//
// Pemakaian:
//
//	go run cmd/seed/main.go
//	make seed-admin         → admin bootstrap saja
//	make seed-pegawai       → import 75 pegawai saja
//	make seed-all           → keduanya
//
// Environment variable yang dibaca:
//
//	DATABASE_URL                - wajib (via .env)
//	BOOTSTRAP_ADMIN_NIP         - opsional (fallback: 196812251998031004)
//	BOOTSTRAP_ADMIN_NAMA        - opsional (fallback: Iwan Fitriady, SH, MH)
//	BOOTSTRAP_ADMIN_PASSWORD    - opsional di dev, WAJIB di production
//	BOOTSTRAP_PEGAWAI_PASSWORD  - opsional di dev, WAJIB di production
//	APP_ENV                     - "production" | "development" (default: development)
//	SEED_MODE                   - "minimal" | "demo" | "admin" | "pegawai" | "all" (default: "minimal")
//
// Seeder idempotent:
//   - admin   : skip kalau sudah ada admin
//   - pegawai : skip per-NIP kalau NIP sudah ada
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
	// 120 detik: cukup untuk import 75 pegawai + master data + users.
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// ─── 4. Tentukan mode ───
	mode := os.Getenv("SEED_MODE")
	if mode == "" {
		mode = "minimal"
	}
	log.Printf("→ Mode seeder: %s", mode)

	// ─── 5. Jalankan sesuai mode ───
	switch mode {
	case "minimal":
		runMinimal(ctx, dbPool, cfg.AppEnv)
	case "demo":
		runDemo(ctx, dbPool, cfg.AppEnv)
	case "admin":
		runAdminOnly(ctx, dbPool, cfg.AppEnv)
	case "pegawai":
		runPegawaiOnly(ctx, dbPool, cfg.AppEnv)
	case "all":
		runAll(ctx, dbPool, cfg.AppEnv)
	default:
		log.Fatalf("FATAL: SEED_MODE tidak dikenal: %q (pilih: minimal | demo | admin | pegawai | all)", mode)
	}

	log.Println("✓ Seeder selesai. Keluar.")
	_ = os.Stdout.Sync()
}

// ==========================================
// RUNNER
// ==========================================

func runAdminOnly(ctx context.Context, db *pgxpool.Pool, appEnv string) {
	log.Println("→ [1/1] Menjalankan seeder admin bootstrap...")
	if err := seeder.SeedAdminBootstrap(ctx, db, appEnv); err != nil {
		log.Fatalf("FATAL: seeder admin gagal: %v", err)
	}
	log.Println("✓ Admin bootstrap selesai.")
}

func runPegawaiOnly(ctx context.Context, db *pgxpool.Pool, appEnv string) {
	log.Println("→ [1/1] Mengimpor 75 pegawai dari Excel...")
	if err := seeder.SeedPegawaiDinasPariwisata(ctx, db, appEnv); err != nil { // ← DIUBAH
		log.Fatalf("FATAL: import pegawai gagal: %v", err)
	}
	log.Println("✓ Import pegawai selesai.")
}

func runMinimal(ctx context.Context, db *pgxpool.Pool, appEnv string) {
	log.Println("→ Menjalankan seeder minimal (admin + master netral)...")
	if err := seeder.SeedMinimal(ctx, db, appEnv); err != nil {
		log.Fatalf("FATAL: seeder minimal gagal: %v", err)
	}
	log.Println("✓ Seeder minimal selesai.")
}

func runDemo(ctx context.Context, db *pgxpool.Pool, appEnv string) {
	log.Println("→ Menjalankan seeder demo Dinas Pariwisata Kalsel...")
	if err := seeder.SeedDemoInstansi(ctx, db); err != nil {
		log.Fatalf("FATAL: seeder demo instansi gagal: %v", err)
	}
	if err := seeder.SeedAdminBootstrap(ctx, db, appEnv); err != nil {
		log.Fatalf("FATAL: seeder admin demo gagal: %v", err)
	}
	if err := seeder.SeedPegawaiDinasPariwisata(ctx, db, appEnv); err != nil {
		log.Fatalf("FATAL: seeder pegawai demo gagal: %v", err)
	}
	log.Println("✓ Seeder demo selesai.")
}

func runAll(ctx context.Context, db *pgxpool.Pool, appEnv string) {
	log.Println("→ [1/2] Menjalankan seeder admin bootstrap...")
	if err := seeder.SeedAdminBootstrap(ctx, db, appEnv); err != nil {
		log.Fatalf("FATAL: seeder admin gagal: %v", err)
	}
	log.Println("✓ Admin bootstrap selesai.")

	log.Println("→ [2/2] Mengimpor 75 pegawai dari Excel...")
	if err := seeder.SeedPegawaiDinasPariwisata(ctx, db, appEnv); err != nil { // ← DIUBAH
		log.Fatalf("FATAL: import pegawai gagal: %v", err)
	}
	log.Println("✓ Import pegawai selesai.")
}
