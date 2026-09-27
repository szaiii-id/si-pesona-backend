package seeder

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"si-pesona-backend/internal/utils/hash"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// KONFIGURASI DEFAULT BOOTSTRAP ADMIN
// ==========================================
// Data diambil dari baris pertama "Data Pegawai Dinas Pariwisata.xlsx":
//
//	Nama        : Iwan Fitriady, SH, MH
//	NIP         : 196812251998031004
//	Jabatan     : Kepala Dinas Pariwisata
//	Eselon      : JPT Pratama
//	Golongan    : IV/d
//	TMT Golongan: 01-02-2026
//	TMT Jabatan : 13-10-2025
//	Satker      : Dinas Pariwisata
//	Jenis       : Struktural
//	Pendidikan  : Ilmu Hukum
const (
	defaultAdminNIP         = "196812251998031004"
	defaultAdminNama        = "Iwan Fitriady, SH, MH"
	defaultAdminPassword    = "sipesona01"
	defaultAdminPendidikan  = "Ilmu Hukum"
	defaultAdminTMTGolongan = "2026-02-01" // dari 01-02-2026
	defaultAdminTMTJabatan  = "2025-10-13" // dari 13-10-2025
)

// ==========================================
// SEEDER UTAMA
// ==========================================
// SeedAdminBootstrap membuat:
//   - Master  : status_pegawai, jenis, eselon, golongan, satuan_kerja, jabatan
//   - Pegawai : 1 baris (admin pertama)
//   - Riwayat : riwayat_golongan + riwayat_jabatan (aktif)
//   - User    : 1 baris admin
//
// Semua insert dalam 1 transaction — kalau ada yang gagal, rollback total.
// Idempotent: kalau sudah ada admin, langsung return tanpa error.
//
// Parameter appEnv:
//   - "production"  → password default TIDAK diizinkan
//   - lainnya       → password default diizinkan (dengan warning)
func SeedAdminBootstrap(ctx context.Context, db *pgxpool.Pool, appEnv string) error {
	// ─── 1. Cek apakah sudah ada admin ───
	var adminExists bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM users
			WHERE role = 'admin' AND deleted_at IS NULL
		)
	`).Scan(&adminExists)
	if err != nil {
		return fmt.Errorf("gagal cek admin existing: %w", err)
	}
	if adminExists {
		log.Println("[seeder] Admin sudah ada, skip bootstrap.")
		return nil
	}

	// ─── 2. Ambil config dari ENV (fallback ke default) ───
	nip := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_NIP"))
	if nip == "" {
		nip = defaultAdminNIP
	}
	if !isAllDigits(nip) {
		return fmt.Errorf("BOOTSTRAP_ADMIN_NIP harus hanya digit, got: %q", nip)
	}

	nama := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_NAMA"))
	if nama == "" {
		nama = defaultAdminNama
	}

	password := os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")
	if password == "" {
		// Tolak password default di production
		if strings.EqualFold(appEnv, "production") {
			return fmt.Errorf(
				"BOOTSTRAP_ADMIN_PASSWORD wajib di-set di production " +
					"(default password hanya untuk dev)",
			)
		}
		password = defaultAdminPassword
		log.Println("[seeder] ⚠️  Pakai password default (dev). Set BOOTSTRAP_ADMIN_PASSWORD di production!")
	}

	// ─── 3. Hash password ───
	hashedPassword, err := hash.HashPassword(password)
	if err != nil {
		return fmt.Errorf("gagal hash password: %w", err)
	}

	// ─── 4. Mulai transaction ───
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// ─── 5. Seed master: status_pegawai ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status)
		VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		return fmt.Errorf("gagal seed status_pegawai: %w", err)
	}

	// ─── 6. Seed master: jenis ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO jenis (id, nama_jenis)
		VALUES (1, 'Struktural')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		return fmt.Errorf("gagal seed jenis: %w", err)
	}

	// ─── 7. Seed master: eselon (JPT Pratama → tingkat 1) ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO eselon (id, nama_eselon, tingkat)
		VALUES (1, 'JPT Pratama', 1)
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		return fmt.Errorf("gagal seed eselon: %w", err)
	}

	// ─── 8. Seed master: golongan (PNS IV/d = Pembina Utama Muda) ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO golongan (id, kategori, kode_ruang, nama_pangkat)
		VALUES (1, 'PNS', 'IV/d', 'Pembina Utama Muda')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		return fmt.Errorf("gagal seed golongan: %w", err)
	}

	// ─── 9. Seed master: satuan_kerja (Dinas Pariwisata) ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO satuan_kerja (id, nama_satuan_kerja)
		VALUES (1, 'Dinas Pariwisata')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		return fmt.Errorf("gagal seed satuan_kerja: %w", err)
	}

	// ─── 10. Seed master: jabatan (Kepala Dinas Pariwisata) ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO jabatan (id, nama_jabatan, jenis_id, eselon_id)
		VALUES (1, 'Kepala Dinas Pariwisata', 1, 1)
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		return fmt.Errorf("gagal seed jabatan: %w", err)
	}

	// ─── 11. Insert pegawai ───
	var pegawaiID int
	err = tx.QueryRow(ctx, `
		INSERT INTO pegawai (
			nip, nama, status_pegawai_id,
			pendidikan_akhir,
			created_by, updated_by
		)
		VALUES ($1, $2, 1, $3, NULL, NULL)
		RETURNING id
	`, nip, nama, defaultAdminPendidikan).Scan(&pegawaiID)
	if err != nil {
		return fmt.Errorf("gagal insert pegawai: %w", err)
	}

	// ─── 12. Insert riwayat_golongan (aktif) ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO riwayat_golongan (
			pegawai_id, golongan_id, tmt_golongan, nomor_sk, is_active
		)
		VALUES ($1, 1, $2, 'BOOTSTRAP', true)
	`, pegawaiID, defaultAdminTMTGolongan); err != nil {
		return fmt.Errorf("gagal insert riwayat_golongan: %w", err)
	}

	// ─── 13. Insert riwayat_jabatan (aktif) ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO riwayat_jabatan (
			pegawai_id, jabatan_id, satuan_kerja_id,
			tmt_jabatan, nomor_sk, is_active
		)
		VALUES ($1, 1, 1, $2, 'BOOTSTRAP', true)
	`, pegawaiID, defaultAdminTMTJabatan); err != nil {
		return fmt.Errorf("gagal insert riwayat_jabatan: %w", err)
	}

	// ─── 14. Insert user admin ───
	if _, err := tx.Exec(ctx, `
		INSERT INTO users (
			pegawai_id, password, role, is_active,
			must_change_password,
			created_by, updated_by
		)
		VALUES ($1, $2, 'admin', true, true, NULL, NULL)
	`, pegawaiID, hashedPassword); err != nil {
		return fmt.Errorf("gagal insert user admin: %w", err)
	}

	// ─── 15. Sinkronkan sequence ke MAX(id) ───
	// Seeder di atas INSERT master data dengan `id` eksplisit (id=1).
	// PostgreSQL TIDAK otomatis menaikkan sequence saat INSERT dengan
	// id eksplisit → sequence tetap di nilai awal (1).
	//
	// Akibatnya, POST berikutnya via API (mis. dari global-setup E2E)
	// mendapat `nextval` = 1 → PRIMARY KEY conflict → HTTP 409.
	//
	// Fix: setelah semua INSERT selesai, set sequence tiap tabel ke
	// MAX(id) dari tabel tersebut. Ini AMAN untuk:
	//   - DB fresh (MAX(id) = 1 → sequence naik ke 1, POST berikutnya = 2)
	//   - DB existing (MAX(id) = 9 → sequence naik ke 9, POST berikutnya = 10)
	//   - Production (idempotent, cuma menyamakan sequence dengan MAX(id))
	sequenceTables := []string{
		"status_pegawai",
		"jenis",
		"eselon",
		"golongan",
		"satuan_kerja",
		"jabatan",
		"pegawai",
		"riwayat_golongan",
		"riwayat_jabatan",
		"users",
	}

	for _, table := range sequenceTables {
		query := fmt.Sprintf(`
			SELECT setval(
				pg_get_serial_sequence('%s', 'id'),
				COALESCE((SELECT MAX(id) FROM %s), 1)
			)
		`, table, table)

		if _, err := tx.Exec(ctx, query); err != nil {
			return fmt.Errorf("gagal sync sequence %s: %w", table, err)
		}
	}

	// ─── 16. Commit ───
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit: %w", err)
	}

	log.Printf("[seeder] ✅ Admin bootstrap dibuat:")
	log.Printf("[seeder]    Nama : %s", nama)
	log.Printf("[seeder]    NIP  : %s", nip)
	log.Printf("[seeder]    Role : admin")
	log.Printf("[seeder]    ⚠️   Password harus diganti saat login pertama (must_change_password=true)")
	return nil
}

// ==========================================
// HELPER
// ==========================================
// isAllDigits cek apakah string hanya berisi 0-9.
// Sesuai constraint DB: check_nip_format CHECK (nip ~ '^[0-9]+$')
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
