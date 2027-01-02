package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"

	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
)

func SetupRouter(db *pgxpool.Pool, cfg *config.Config, holidayServices ...service.HariLiburService) *chi.Mux {
	r := chi.NewRouter()

	validate := validator.New()

	satkerRepo := repository.NewSatkerRepository(db)
	satkerService := service.NewSatkerService(satkerRepo)
	satkerHandler := NewSatkerHandler(satkerService, validate)

	jenisRepo := repository.NewJenisRepository(db)
	jenisService := service.NewJenisService(jenisRepo)
	jenisHandler := NewJenisHandler(jenisService, validate)

	eselonRepo := repository.NewEselonRepository(db)
	eselonService := service.NewEselonService(eselonRepo)
	eselonHandler := NewEselonHandler(eselonService, validate)

	jabatanRepo := repository.NewJabatanRepository(db)
	jabatanService := service.NewJabatanService(jabatanRepo)
	jabatanHandler := NewJabatanHandler(jabatanService, validate)

	golonganRepo := repository.NewGolonganRepository(db)
	golonganService := service.NewGolonganService(golonganRepo)
	golonganHandler := NewGolonganHandler(golonganService, validate)

	statusPegawaiRepo := repository.NewStatusPegawaiRepository(db)
	statusPegawaiService := service.NewStatusPegawaiService(statusPegawaiRepo)
	statusPegawaiHandler := NewStatusPegawaiHandler(statusPegawaiService, validate)

	jenisCutiRepo := repository.NewJenisCutiRepository(db)
	jenisCutiService := service.NewJenisCutiService(jenisCutiRepo)
	jenisCutiHandler := NewJenisCutiHandler(jenisCutiService, validate)

	userRepo := repository.NewUserRepository(db)
	auditUserRepo := repository.NewAuditUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)

	authService := service.NewAuthService(userRepo, refreshTokenRepo)
	authHandler := NewAuthHandler(authService, validate, cfg.AppEnv)

	userService := service.NewUserService(userRepo, auditUserRepo)
	userHandler := NewUserHandler(userService, validate)

	auditNIPRepo := repository.NewAuditNIPRepository(db)
	pegawaiRepo := repository.NewPegawaiRepository(db)
	pegawaiService := service.NewPegawaiService(pegawaiRepo, userRepo, auditNIPRepo)

	kuotaCutiRepo := repository.NewKuotaCutiRepository(db)
	kuotaCutiService := service.NewKuotaCutiService(kuotaCutiRepo, pegawaiRepo, jenisCutiRepo)

	kuotaCutiExportService := service.NewKuotaCutiExportService(kuotaCutiRepo, pegawaiRepo, jenisCutiRepo)
	kuotaCutiImportService := service.NewKuotaCutiImportService(kuotaCutiRepo, pegawaiRepo, jenisCutiRepo)

	kuotaCutiHandler := NewKuotaCutiHandler(kuotaCutiService, kuotaCutiExportService, kuotaCutiImportService, validate)

	instansiRepo := repository.NewInstansiRepository(db)
	instansiService := service.NewInstansiService(instansiRepo, cfg.UploadDir)
	instansiHandler := NewInstansiHandler(instansiService, validate)

	pengajuanCutiRepo := repository.NewPengajuanCutiRepository(db)
	hariLiburRepo := repository.NewHariLiburRepository(db)
	hariLiburService := service.NewHariLiburService(hariLiburRepo, cfg.HolidaySyncURL, cfg.HolidaySyncTimeout)
	if len(holidayServices) > 0 && holidayServices[0] != nil {
		hariLiburService = holidayServices[0]
	}
	hariLiburHandler := NewHariLiburHandler(hariLiburService, validate)
	lampiranCutiRepo := repository.NewLampiranCutiRepository(db)
	pengajuanCutiService := service.NewPengajuanCutiService(
		pengajuanCutiRepo, pegawaiRepo, jenisCutiRepo, kuotaCutiRepo, userRepo,
		service.WithHariLiburRepository(hariLiburRepo),
		service.WithLampiranSupport(lampiranCutiRepo, cfg.UploadDir),
		service.WithInstansiProvider(instansiService),
	)
	pengajuanCutiHandler := NewPengajuanCutiHandler(pengajuanCutiService, validate)
	cutiKalenderRepo := repository.NewCutiKalenderRepository(db)
	cutiKalenderService := service.NewCutiKalenderService(cutiKalenderRepo)
	cutiKalenderHandler := NewCutiKalenderHandler(cutiKalenderService)
	cutiAturanService := service.NewCutiAturanService(jenisCutiRepo, hariLiburRepo)
	cutiAturanHandler := NewCutiAturanHandler(cutiAturanService, validate)
	lampiranCutiService := service.NewLampiranCutiService(lampiranCutiRepo, cfg.UploadDir)
	lampiranCutiHandler := NewLampiranCutiHandler(lampiranCutiService, pengajuanCutiService)

	var cetakOpts []service.CutiCetakOption
	if cfg.GotenbergURL != "" {
		cetakOpts = append(cetakOpts, service.WithConverter(
			converter.NewGotenberg(cfg.GotenbergURL, cfg.GotenbergTimeout),
		))
	}
	cutiCetakService := service.NewCutiCetakService(
		pengajuanCutiRepo, pegawaiRepo, jenisCutiRepo, kuotaCutiRepo,
		instansiService, cetakOpts...,
	)
	cutiCetakHandler := NewCutiCetakHandler(cutiCetakService, pengajuanCutiService)

	pegawaiExportService := service.NewPegawaiExportService(
		pegawaiRepo, statusPegawaiRepo, golonganRepo, jabatanRepo, satkerRepo,
	)
	pegawaiImportService := service.NewPegawaiImportService(
		pegawaiRepo, statusPegawaiRepo, golonganRepo, jabatanRepo, satkerRepo,
	)
	pegawaiHandler := NewPegawaiHandler(pegawaiService, pegawaiExportService, pegawaiImportService, validate)

	riwayatGolonganRepo := repository.NewRiwayatGolonganRepository(db)
	riwayatGolonganService := service.NewRiwayatGolonganService(riwayatGolonganRepo, pegawaiRepo)
	riwayatGolonganHandler := NewRiwayatGolonganHandler(riwayatGolonganService, validate)

	riwayatJabatanRepo := repository.NewRiwayatJabatanRepository(db)
	riwayatJabatanService := service.NewRiwayatJabatanService(riwayatJabatanRepo, pegawaiRepo)
	riwayatJabatanHandler := NewRiwayatJabatanHandler(riwayatJabatanService, validate)

	informasiRepo := repository.NewInformasiRepository(db)
	informasiService := service.NewInformasiService(informasiRepo, cfg.UploadDir)
	informasiHandler := NewInformasiHandler(informasiService, validate)

	suratTugasRepo := repository.NewSuratTugasRepository(db)
	var sptOpts []service.SuratTugasOption
	if cfg.GotenbergURL != "" {
		sptOpts = append(sptOpts, service.WithSuratTugasConverter(
			converter.NewGotenberg(cfg.GotenbergURL, cfg.GotenbergTimeout),
		))
	}
	suratTugasService := service.NewSuratTugasService(
		suratTugasRepo, pegawaiRepo, instansiService, sptOpts...,
	)
	suratTugasHandler := NewSuratTugasHandler(suratTugasService, validate)

	jenisSuratRepo := repository.NewJenisSuratRepository(db)
	jenisSuratService := service.NewJenisSuratService(jenisSuratRepo)
	jenisSuratHandler := NewJenisSuratHandler(jenisSuratService, validate)
	nomorSuratRepo := repository.NewNomorSuratRepository(db)
	sppdRepo := repository.NewSppdRepository(db)
	var sppdOpts []service.SppdOption
	if cfg.GotenbergURL != "" {
		sppdOpts = append(sppdOpts, service.WithSppdConverter(
			converter.NewGotenberg(cfg.GotenbergURL, cfg.GotenbergTimeout),
		))
	}
	sppdService := service.NewSppdService(
		sppdRepo, suratTugasRepo, pegawaiRepo, instansiService, sppdOpts...,
	)
	sppdHandler := NewSppdHandler(sppdService, validate)

	rincianRepo := repository.NewRincianBiayaRepository(db)
	var rincianOpts []service.RincianBiayaOption
	if cfg.GotenbergURL != "" {
		rincianOpts = append(rincianOpts, service.WithRincianBiayaConverter(
			converter.NewGotenberg(cfg.GotenbergURL, cfg.GotenbergTimeout),
		))
	}
	rincianService := service.NewRincianBiayaService(rincianRepo, sppdRepo, instansiService, rincianOpts...)
	rincianHandler := NewRincianBiayaHandler(rincianService, validate)

	buktiRepo := repository.NewBuktiPerjalananRepository(db)
	buktiService := service.NewBuktiPerjalananService(buktiRepo, sppdRepo, cfg.UploadDir)
	buktiHandler := NewBuktiPerjalananHandler(buktiService, validate)

	kwitansiRepo := repository.NewKwitansiRepository(db)
	var kwitansiOpts []service.KwitansiOption
	if cfg.GotenbergURL != "" {
		kwitansiOpts = append(kwitansiOpts, service.WithKwitansiConverter(
			converter.NewGotenberg(cfg.GotenbergURL, cfg.GotenbergTimeout),
		))
	}
	kwitansiService := service.NewKwitansiService(
		kwitansiRepo, rincianRepo, sppdRepo, instansiService, kwitansiOpts...,
	)
	kwitansiHandler := NewKwitansiHandler(kwitansiService, validate)

	laporanRepo := repository.NewLaporanPDRepository(db)
	var laporanOpts []service.LaporanPDOption
	if cfg.GotenbergURL != "" {
		laporanOpts = append(laporanOpts, service.WithLaporanPDConverter(
			converter.NewGotenberg(cfg.GotenbergURL, cfg.GotenbergTimeout),
		))
	}
	laporanService := service.NewLaporanPDService(laporanRepo, suratTugasRepo, instansiService, cfg.UploadDir, laporanOpts...)
	laporanHandler := NewLaporanPDHandler(laporanService, validate)
	laporanKeuanganRepo := repository.NewLaporanKeuanganRepository(db)
	laporanKeuanganService := service.NewLaporanKeuanganService(laporanKeuanganRepo)
	laporanKeuanganHandler := NewLaporanKeuanganHandler(laporanKeuanganService, validate)
	auditDokumenRepo := repository.NewAuditDokumenRepository(db)
	var bundleConverter converter.BundleConverter
	if cfg.GotenbergURL != "" {
		bundleConverter = converter.NewGotenberg(cfg.GotenbergURL, 60*time.Second)
	}
	bundleSpjService := service.NewBundleSPJService(
		suratTugasRepo, sppdRepo, rincianRepo, kwitansiRepo, buktiRepo,
		laporanRepo, auditDokumenRepo, instansiService, cfg.UploadDir, bundleConverter,
	)
	bundleSpjHandler := NewBundleSPJHandler(bundleSpjService)
	nomorSuratService := service.NewNomorSuratService(
		jenisSuratRepo, nomorSuratRepo, instansiService, cfg.UploadDir,
		service.WithSuratTugasRepository(suratTugasRepo),
		service.WithSppdRepository(sppdRepo),
		service.WithPegawaiRepository(pegawaiRepo),
	)
	nomorSuratHandler := NewNomorSuratHandler(nomorSuratService, validate)

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(RequestLogger)
	r.Use(middleware.Recoverer)
	r.Use(SecurityHeaders)
	r.Use(CorsMiddleware(cfg.CORSAllowedOrigins))
	r.Use(MaxBodyBytes(cfg.MaxRequestBytes))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	loginLimiter := NewRateLimiter(cfg.RateLimitLogin, cfg.RateLimitWindow).Middleware
	refreshLimiter := NewRateLimiter(cfg.RateLimitRefresh, cfg.RateLimitWindow).Middleware

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(AllowContentTypeStripped("application/json", "multipart/form-data"))

		r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{
				"status": "success", "message": "SI-PESONA API V1 is running smoothly!",
			})
		})

		// Logo instansi publik agar bisa ditampilkan langsung di browser.
		r.Get("/pengaturan/instansi/logo", instansiHandler.Logo)

		// Endpoint publik tanpa access token.
		r.With(loginLimiter).Post("/auth/login", authHandler.Login)
		r.With(refreshLimiter).Post("/auth/refresh", authHandler.Refresh)
		r.Post("/auth/logout", authHandler.Logout)

		r.Group(func(r chi.Router) {
			r.Use(AuthMiddleware(authService))

			// Tetap bisa diakses saat user wajib ganti password.
			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/change-password", authHandler.ChangePassword)

			r.Group(func(r chi.Router) {
				r.Use(RequirePasswordChanged)

				// Hari libur: baca untuk semua user terautentikasi.
				hariLiburHandler.RegisterReadRoutes(r)
				r.Group(func(r chi.Router) {
					r.Use(RequireRole("admin", "operator"))
					hariLiburHandler.RegisterMutationRoutes(r)
				})

				// Informasi: baca semua user, mutasi admin/operator.
				informasiHandler.RegisterReadRoutes(r)
				r.Group(func(r chi.Router) {
					r.Use(RequireRole("admin", "operator"))
					informasiHandler.RegisterMutationRoutes(r)
				})

				// Surat Perintah Tugas: baca/cetak/export sesuai kepemilikan,
				// mutasi dan next-nomor diperiksa di handler/service.
				suratTugasHandler.RegisterRoutes(r)

				// Penomoran Surat dan SPPD: otorisasi halus (draft, kepemilikan,
				// publish/backdate, export penuh) diperiksa di service.
				jenisSuratHandler.MountReadRoutes(r)
				nomorSuratHandler.MountReadRoutes(r)
				nomorSuratHandler.MountMutationRoutes(r)
				sppdHandler.MountReadRoutes(r)
				sppdHandler.MountMutationRoutes(r)
				laporanKeuanganHandler.MountReadRoutes(r)
				bundleSpjHandler.MountReadRoutes(r)

				r.Group(func(r chi.Router) {
					r.Use(RequireRole("admin", "operator", "pimpinan"))
					rincianHandler.MountReadRoutes(r)
					buktiHandler.MountReadRoutes(r)
					kwitansiHandler.MountReadRoutes(r)
					laporanHandler.MountReadRoutes(r)
					r.Group(func(r chi.Router) {
						r.Use(RequireRole("admin", "operator"))
						jenisSuratHandler.MountMutationRoutes(r)
						rincianHandler.MountMutationRoutes(r)
						buktiHandler.MountMutationRoutes(r)
						kwitansiHandler.MountMutationRoutes(r)
						laporanHandler.MountMutationRoutes(r)
					})
				})

				// User management: admin & operator.
				r.Group(func(r chi.Router) {
					r.Use(RequireRole("admin", "operator"))
					userHandler.RegisterRoutes(r)
				})

				// Master data & pegawai: baca semua user, mutasi admin/operator.
				r.Group(func(r chi.Router) {
					r.Use(RequireWriteRole("admin", "operator"))
					satkerHandler.RegisterRoutes(r)
					jenisHandler.RegisterRoutes(r)
					eselonHandler.RegisterRoutes(r)
					jabatanHandler.RegisterRoutes(r)
					golonganHandler.RegisterRoutes(r)
					statusPegawaiHandler.RegisterRoutes(r)
					jenisCutiHandler.RegisterRoutes(r)
					kuotaCutiHandler.RegisterRoutes(r)
					pegawaiHandler.RegisterRoutes(r)
					riwayatGolonganHandler.RegisterRoutes(r)
					riwayatJabatanHandler.RegisterRoutes(r)
					instansiHandler.RegisterRoutes(r)
				})

				// Cuti punya aturan kepemilikan sendiri di handler.
				cutiAturanHandler.RegisterRoutes(r)
				cutiKalenderHandler.RegisterRoutes(r)
				pengajuanCutiHandler.RegisterRoutes(r)
				lampiranCutiHandler.RegisterRoutes(r)
				cutiCetakHandler.RegisterRoutes(r)
			})
		})
	})

	return r
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
