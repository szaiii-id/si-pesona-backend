package handler

import (
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"

	embedFS "si-pesona-backend/embed"
	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
)

func SetupRouter(db *pgxpool.Pool) *chi.Mux {
	r := chi.NewRouter()

	// ==========================================
	// 0. INISIALISASI VALIDATOR & WIRING DEPENDENSI
	// ==========================================
	validate := validator.New()

	// --- Wiring Satuan Kerja ---
	satkerRepo := repository.NewSatkerRepository(db)
	satkerService := service.NewSatkerService(satkerRepo)
	satkerHandler := NewSatkerHandler(satkerService, validate)

	// --- Wiring Jenis ---
	jenisRepo := repository.NewJenisRepository(db)
	jenisService := service.NewJenisService(jenisRepo)
	jenisHandler := NewJenisHandler(jenisService, validate)

	// --- Wiring Eselon ---
	eselonRepo := repository.NewEselonRepository(db)
	eselonService := service.NewEselonService(eselonRepo)
	eselonHandler := NewEselonHandler(eselonService, validate)

	// --- Wiring Jabatan ---
	jabatanRepo := repository.NewJabatanRepository(db)
	jabatanService := service.NewJabatanService(jabatanRepo)
	jabatanHandler := NewJabatanHandler(jabatanService, validate)

	// --- Wiring Golongan ---
	golonganRepo := repository.NewGolonganRepository(db)
	golonganService := service.NewGolonganService(golonganRepo)
	golonganHandler := NewGolonganHandler(golonganService, validate)

	// --- Wiring Status Pegawai ---
	statusPegawaiRepo := repository.NewStatusPegawaiRepository(db)
	statusPegawaiService := service.NewStatusPegawaiService(statusPegawaiRepo)
	statusPegawaiHandler := NewStatusPegawaiHandler(statusPegawaiService, validate)

	// --- Wiring Jenis Cuti ---
	jenisCutiRepo := repository.NewJenisCutiRepository(db)
	jenisCutiService := service.NewJenisCutiService(jenisCutiRepo)
	jenisCutiHandler := NewJenisCutiHandler(jenisCutiService, validate)

	// --- Wiring User ---
	userRepo := repository.NewUserRepository(db)
	auditUserRepo := repository.NewAuditUserRepository(db)

	// --- Wiring Auth ---
	authService := service.NewAuthService(userRepo)
	authHandler := NewAuthHandler(authService, validate, os.Getenv("APP_ENV"))

	// --- Wiring User Management ---
	userService := service.NewUserService(userRepo, auditUserRepo)
	userHandler := NewUserHandler(userService, validate)

	// --- Wiring Pegawai ---
	auditNIPRepo := repository.NewAuditNIPRepository(db)
	pegawaiRepo := repository.NewPegawaiRepository(db)
	pegawaiService := service.NewPegawaiService(pegawaiRepo, userRepo, auditNIPRepo)

	// --- Wiring Kuota Cuti ---
	kuotaCutiRepo := repository.NewKuotaCutiRepository(db)
	kuotaCutiService := service.NewKuotaCutiService(kuotaCutiRepo, pegawaiRepo, jenisCutiRepo)

	// Export/Import service
	kuotaCutiExportService := service.NewKuotaCutiExportService(
		kuotaCutiRepo,
		pegawaiRepo,
		jenisCutiRepo,
	)
	kuotaCutiImportService := service.NewKuotaCutiImportService(
		kuotaCutiRepo,
		pegawaiRepo,
		jenisCutiRepo,
	)

	kuotaCutiHandler := NewKuotaCutiHandler(
		kuotaCutiService,
		kuotaCutiExportService,
		kuotaCutiImportService,
		validate,
	)

	// --- Wiring Pengajuan Cuti ---
	pengajuanCutiRepo := repository.NewPengajuanCutiRepository(db)
	pengajuanCutiService := service.NewPengajuanCutiService(pengajuanCutiRepo, pegawaiRepo, jenisCutiRepo, kuotaCutiRepo, userRepo)
	pengajuanCutiHandler := NewPengajuanCutiHandler(pengajuanCutiService, validate)

	// --- Wiring Cuti Cetak ---
	cutiCetakService := service.NewCutiCetakService(
		pengajuanCutiRepo,
		pegawaiRepo,
		jenisCutiRepo,
		kuotaCutiRepo,
		config.Get().TemplateDir,
	)
	cutiCetakHandler := NewCutiCetakHandler(cutiCetakService)

	// ==========================================
	// F3 — Wiring Export & Import Excel
	// ==========================================
	pegawaiExportService := service.NewPegawaiExportService(
		pegawaiRepo,
		statusPegawaiRepo,
		golonganRepo,
		jabatanRepo,
		satkerRepo,
	)

	pegawaiImportService := service.NewPegawaiImportService(
		pegawaiRepo,
		statusPegawaiRepo,
		golonganRepo,
		jabatanRepo,
		satkerRepo,
	)

	pegawaiHandler := NewPegawaiHandler(
		pegawaiService,
		pegawaiExportService,
		pegawaiImportService,
		validate,
	)

	// --- Wiring Riwayat Golongan ---
	riwayatGolonganRepo := repository.NewRiwayatGolonganRepository(db)
	riwayatGolonganService := service.NewRiwayatGolonganService(riwayatGolonganRepo, pegawaiRepo)
	riwayatGolonganHandler := NewRiwayatGolonganHandler(riwayatGolonganService, validate)

	// --- Wiring Riwayat Jabatan ---
	riwayatJabatanRepo := repository.NewRiwayatJabatanRepository(db)
	riwayatJabatanService := service.NewRiwayatJabatanService(riwayatJabatanRepo, pegawaiRepo)
	riwayatJabatanHandler := NewRiwayatJabatanHandler(riwayatJabatanService, validate)

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(CorsMiddleware())

	// ==========================================
	// 1. API ROUTES (BACKEND)
	// ==========================================
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(AllowContentTypeStripped("application/json", "multipart/form-data"))

		r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "success", "message": "SI-PESONA API V1 is running smoothly!"}`))
		})

		// ==========================================
		// ENDPOINT PUBLIK (tanpa auth)
		// ==========================================
		r.Post("/auth/login", authHandler.Login)
		r.Post("/auth/logout", authHandler.Logout)

		// ==========================================
		// ENDPOINT DENGAN JWT MIDDLEWARE
		// ==========================================
		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware)

			// Auth endpoints yang butuh login
			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/change-password", authHandler.ChangePassword)

			// ==========================================
			// USER MANAGEMENT — admin & operator only
			// ==========================================
			r.Group(func(r chi.Router) {
				r.Use(RequireRole("admin", "operator"))
				userHandler.RegisterRoutes(r)
			})

			// Master data
			satkerHandler.RegisterRoutes(r)
			jenisHandler.RegisterRoutes(r)
			eselonHandler.RegisterRoutes(r)
			jabatanHandler.RegisterRoutes(r)
			golonganHandler.RegisterRoutes(r)
			statusPegawaiHandler.RegisterRoutes(r)

			// Cuti — PENTING: urutan mempengaruhi matching
			// PengajuanCutiHandler daftarkan dulu (untuk /cuti, /cuti/{id})
			// CutiCetakHandler daftarkan setelah (untuk /cuti/{id}/cetak-*)
			jenisCutiHandler.RegisterRoutes(r)
			kuotaCutiHandler.RegisterRoutes(r)
			pengajuanCutiHandler.RegisterRoutes(r)
			cutiCetakHandler.RegisterRoutes(r)

			// Pegawai
			pegawaiHandler.RegisterRoutes(r)

			// Riwayat
			riwayatGolonganHandler.RegisterRoutes(r)
			riwayatJabatanHandler.RegisterRoutes(r)
		})
	})

	// ==========================================
	// 2. FRONTEND SPA ROUTES (SVELTEKIT)
	// ==========================================
	distFS, err := fs.Sub(embedFS.FrontendFiles, "dist")
	if err != nil {
		panic("Gagal memuat frontend statis. Pastikan sudah melakukan 'make build' sebelum kompilasi: " + err.Error())
	}

	fileServer := http.FileServer(http.FS(distFS))

	r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/")
		_, err := fs.Stat(distFS, path)
		if err == nil && path != "" {
			fileServer.ServeHTTP(w, r)
			return
		}

		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	}))

	return r
}
