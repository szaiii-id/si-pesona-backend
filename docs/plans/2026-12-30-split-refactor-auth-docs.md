# Rencana Implementasi: Pemisahan Repo, Modularisasi, Auth Bearer, dan Dokumen Word/PDF

Tanggal: 2026-12-30
Status: Implemented

## 1. Ruang Lingkup

Pemisahan SI-PESONA menjadi repo terpisah:

- `si-pesona-backend`: Go modular monolith REST API.
- `si-pesona-web`: SvelteKit static SPA.
- `si-pesona-mobile`: disiapkan untuk tahap berikutnya, belum diimplementasikan.

Prinsip:

- Tetap monolith modular dan satu PostgreSQL, bukan microservices.
- Web dan API berada di origin berbeda.
- Tidak menggunakan cookie untuk autentikasi.
- Template Word `.docx` tetap dipakai. Output dokumen dapat berupa Word atau PDF.
- Tidak ada fitur mobile, approval workflow, Redis, Kubernetes, atau template editor pada tahap ini.

## 2. Arsitektur Target

### Backend

- `cmd/api`: composition root dan HTTP server.
- `cmd/seed`: seeder.
- `internal/platform`: config, database, logging, token, middleware, response, converter.
- `internal/handler`, `internal/service`, `internal/repository`, `internal/entity`, `internal/dto`: lapisan modular yang sudah ada dipertahankan sebagai batas separation of concerns, dengan penambahan platform dan auth yang terisolasi.
- Tidak ada embed frontend atau fallback SPA.
- CORS dari environment allowlist, tanpa credentials.
- Health check `/healthz` dan `/readyz`.
- Structured logging `log/slog` dan request ID.

### Autentikasi

- Access token: JWT HS256, 15 menit, `token_version`, issuer, subject.
- Refresh token: opaque random 256-bit, disimpan sebagai hash SHA-256 di tabel `refresh_tokens`.
- Rotasi refresh token setiap refresh, deteksi reuse dan pencabutan seluruh family.
- Logout mencabut refresh token.
- Ganti password mencabut semua refresh token dan menaikkan `token_version`.
- Middleware memeriksa Bearer token, user aktif, `token_version`, role terbaru, dan `must_change_password`.
- Rate limit endpoint login dan refresh.
- Web: access token di memori, refresh token di `sessionStorage` (opsional persistensi), auto-refresh single-flight, retry sekali.

### Dokumen

- `GET /api/v1/cuti/{id}/cetak-surat?format=docx|pdf`
- `GET /api/v1/cuti/{id}/cetak-formulir?format=docx|pdf`
- DOCX dirender dari template yang ada.
- PDF dihasilkan dari DOCX terisi melalui Gotenberg internal.
- `Content-Disposition` diekspos pada CORS.
- UI menyediakan pilihan Word dan PDF.

### Database

- Migrasi `refresh_tokens` dan `users.token_version`.
- Index pada foreign key dan kolom pencarian token.
- Perbaikan transaksi kuota/cuti dan validasi bisnis.
- Perbaikan otorisasi kepemilikan cuti dan RBAC.

### Frontend

- `apiClient` terpusat: Bearer, refresh otomatis, upload multipart, download blob.
- Hapus seluruh `credentials: 'include'`.
- `VITE_API_URL` absolut; `envDir` dihapus; referensi `../backend` dihapus.
- Restore sesi memakai refresh token, bukan cookie.
- Security header/CSP melalui hosting.
- Unit test, svelte-check, build, dan E2E yang tidak bergantung source backend.

### Infrastruktur

- Docker multi-stage untuk backend dan web.
- Docker Compose: PostgreSQL, API, Gotenberg.
- Backend mempublikasikan image ke GHCR untuk E2E repo web.
- CI per repo: backend (`go test`, build, vet), web (`bun test`, check, build, E2E opsional).
- Dokumentasi `.env.example`, README, dan panduan deploy.
- OpenAPI untuk kontrak auth, health, dan dokumen.

### MCP

- Hapus entri MCP `github` lama yang menunjuk token `github-pat-si-pesona`.
- Pertahankan `github-sipesona-backend`, `github-sipesona-frontend`, `github-sipesona-mobile`.

## 3. Urutan Pengerjaan

1. Siapkan rencana ini dan bersihkan konfigurasi MCP lama.
2. Ekstrak `backend/` ke `si-pesona-backend` dan `frontend/` ke `si-pesona-web` dengan riwayat git.
3. Backend: hapus embed, tambah platform config/logging/health/CORS, migrasi auth, refresh token, middleware Bearer, rate limit.
4. Backend: perbaiki otorisasi cuti, RBAC, validasi/transaksi, error bisnis, debug print.
5. Backend: endpoint Word/PDF + Gotenberg, Docker, CI, dokumentasi.
6. Frontend: token store, apiClient Bearer + refresh single-flight, download/upload helper.
7. Frontend: auth restore/logout, halaman cuti Word/PDF, hapus cookie/credentials, konfigurasi env/build.
8. Frontend: Docker/nginx, CI, dokumentasi, E2E.
9. Verifikasi build/test/lint, commit, dan push ke repo masing-masing.

## 4. Kriteria Selesai

- Tidak ada cookie auth di backend/frontend.
- Login mengembalikan access dan refresh token; refresh berotasi; logout mencabut token.
- User nonaktif dan perubahan password langsung membatalkan akses.
- CORS hanya allowlist origin web, tanpa credentials, expose `Content-Disposition`.
- Endpoint cuti memeriksa kepemilikan; endpoint mutasi master dibatasi role.
- Surat/formulir dapat diunduh sebagai DOCX dan PDF.
- Backend dan web dapat di-build dan dites mandiri.
- Tidak ada referensi path monorepo atau embed frontend.
- MCP lama sudah dihapus; tiga MCP repo baru tetap terhubung.

## 5. Hasil Implementasi

- Repo `si-pesona-backend` dan `si-pesona-web` dibuat dari riwayat monorepo dengan `git subtree split`.
- Backend: embed dihapus, CORS dari env, health check, structured logging, rate limit, refresh token hashing/rotasi/reuse detection, `token_version`, middleware Bearer, RBAC, kepemilikan cuti, transaksi kuota–cuti, error bisnis, dan endpoint Word/PDF via Gotenberg.
- Frontend: `tokenStore`, `apiClient` Bearer + refresh single-flight, upload/download helper, restore sesi tanpa cookie, tombol Word/PDF pada detail cuti, Docker/nginx + CSP, CI.
- MCP `github` lama dihapus dari `opencode.json`.
- Verifikasi: `go test ./...` lulus, unit test frontend 490 lulus, `svelte-check` 0 error, build frontend sukses, alur login/refresh/reuse/logout dan CORS diuji terhadap API nyata.
