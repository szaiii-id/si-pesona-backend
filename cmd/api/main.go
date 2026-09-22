package main

import (
	"log"
	"net/http"

	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/handler"
)

func main() {
	// ==========================================
	// 1. Load & Validasi Config dari ENV
	// ==========================================
	// config.Load() akan:
	//   - Coba load file .env (kalau ada, untuk lokal)
	//   - Baca env via os.Getenv() (untuk CI/production)
	//   - Validasi env wajib (DATABASE_URL, JWT_SECRET)
	//   - Return error kalau ada yang kosong (fail-fast)
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("FATAL: %v\n"+
			"Petunjuk:\n"+
			"  - Lokal : set di file .env, lalu jalankan `make dev-be`\n"+
			"  - CI    : set di .github/workflows/ci-frontend.yml (env:)\n"+
			"  - Prod  : set di environment server (systemd/docker/k8s)", err)
	}
	log.Printf("✓ Config loaded (port=%s, JWT expiry=%sh)", cfg.Port, cfg.JWTExpiryHours)

	// ==========================================
	// 2. Inisialisasi Database Pool
	// ==========================================
	dbPool := config.ConnectDB(cfg.DatabaseURL)
	defer dbPool.Close()

	// ==========================================
	// 3. Inisialisasi Router
	// ==========================================
	r := handler.SetupRouter(dbPool)

	// ==========================================
	// 4. Jalankan Server
	// ==========================================
	log.Printf("SI-PESONA Backend Server is running on port %s...", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
