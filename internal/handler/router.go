package handler

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	embedFS "si-pesona-backend/embed" // Sesuaikan dengan nama module Anda
)

// SetupRouter initializes all API routes and serves the Frontend SPA
func SetupRouter(db *pgxpool.Pool) *chi.Mux {
	r := chi.NewRouter()

	// Standard middlewares (Global)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// ==========================================
	// 1. API ROUTES (BACKEND)
	// ==========================================
	r.Route("/api/v1", func(r chi.Router) {
		// Pindahkan middleware JSON hanya untuk endpoint API
		r.Use(middleware.AllowContentType("application/json"))

		r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "success", "message": "SI-PESONA API V1 is running smoothly!"}`))
		})
	})

	// ==========================================
	// 2. FRONTEND SPA ROUTES (SVELTEKIT)
	// ==========================================
	// Ekstrak sub-folder "dist" dari hasil embed
	distFS, err := fs.Sub(embedFS.FrontendFiles, "dist")
	if err != nil {
		panic("Gagal memuat frontend statis. Pastikan sudah melakukan 'make build' sebelum kompilasi: " + err.Error())
	}

	fileServer := http.FileServer(http.FS(distFS))

	// Tangkap semua rute selain /api/v1
	r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Cegah fallback frontend jika ada typo di endpoint API
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		// Bersihkan path
		path := strings.TrimPrefix(r.URL.Path, "/")

		// Cek apakah file fisik tersebut ada di folder dist (misal: CSS, JS, logo.png)
		_, err := fs.Stat(distFS, path)
		if err == nil && path != "" {
			fileServer.ServeHTTP(w, r)
			return
		}

		// Jika file tidak ada (misal user akses /login atau /dashboard),
		// paksa kembalikan index.html agar routing ditangani oleh SvelteKit
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	}))

	return r
}
