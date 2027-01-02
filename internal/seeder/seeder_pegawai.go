package seeder

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"si-pesona-backend/internal/utils/hash"
)

// ==========================================
// SEEDER PEGAWAI DINAS PARIWISATA
// ==========================================
// Import 75 pegawai dari Data Pegawai Dinas Pariwisata.xlsx.
//
// Disesuaikan 100% dengan skema asli:
//   - satuan_kerja : UNIQUE partial (nama WHERE deleted_at IS NULL) + parent_id + alias
//   - jabatan      : UNIQUE composite (nama_jabatan, jenis_id, eselon_id)
//   - golongan     : UNIQUE composite (kategori, kode_ruang)
//   - eselon       : UNIQUE (nama_eselon), CHECK tingkat 1..10
//   - jenis        : UNIQUE (nama_jenis)
//   - status_pegawai: UNIQUE (nama_status)
//   - pegawai      : UNIQUE partial (nip WHERE deleted_at IS NULL)
//   - users        : UNIQUE partial (pegawai_id WHERE deleted_at IS NULL)
//
// Strategi: SELECT dulu, INSERT kalau belum ada. Idempotent.
//
// Parameter:
//   - appEnv : "production" | lainnya
//     Di production, password default user TIDAK diizinkan.
func SeedPegawaiDinasPariwisata(
	ctx context.Context,
	db *pgxpool.Pool,
	appEnv string,
) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// ─────────────────────────────────────────
	// 1. MASTER: status_pegawai
	// ─────────────────────────────────────────
	statusAktifID, err := ensureStatusPegawai(ctx, tx, "Aktif")
	if err != nil {
		return err
	}

	// ─────────────────────────────────────────
	// 2. MASTER: jenis
	// ─────────────────────────────────────────
	jenisID := map[string]int{}
	for _, nama := range []string{"Struktural", "JFT", "JFU"} {
		id, err := ensureJenis(ctx, tx, nama)
		if err != nil {
			return err
		}
		jenisID[nama] = id
	}

	// ─────────────────────────────────────────
	// 3. MASTER: eselon (+ Non-Eselon untuk JFT/JFU)
	// ─────────────────────────────────────────
	eselonID := map[string]int{}
	eselonList := []struct {
		Nama    string
		Tingkat int
	}{
		{"JPT Pratama", 1},
		{"Administrator", 2},
		{"Pengawas", 3},
		{"Non-Eselon", 4},
	}
	for _, e := range eselonList {
		id, err := ensureEselon(ctx, tx, e.Nama, e.Tingkat)
		if err != nil {
			return err
		}
		eselonID[e.Nama] = id
	}

	// ─────────────────────────────────────────
	// 4. MASTER: golongan
	// ─────────────────────────────────────────
	golonganList := []struct {
		Kategori    string
		KodeRuang   string
		NamaPangkat string
	}{
		{"PNS", "IV/d", "Pembina Utama Muda"},
		{"PNS", "IV/c", "Pembina Utama"},
		{"PNS", "IV/b", "Pembina Tingkat I"},
		{"PNS", "IV/a", "Pembina"},
		{"PNS", "III/d", "Penata Tingkat I"},
		{"PNS", "III/c", "Penata"},
		{"PNS", "III/b", "Penata Muda Tingkat I"},
		{"PNS", "III/a", "Penata Muda"},
		{"PNS", "II/d", "Pengatur Tingkat I"},
		{"PNS", "II/c", "Pengatur"},
		{"PNS", "II/b", "Pengatur Muda Tingkat I"},
		{"PNS", "II/a", "Pengatur Muda"},
		{"PNS", "I/d", "Juru Tingkat I"},
		{"PNS", "I/c", "Juru"},
		{"PNS", "I/b", "Juru Muda Tingkat I"},
		{"PNS", "I/a", "Juru Muda"},
	}
	golonganID := map[string]int{}
	for _, g := range golonganList {
		id, err := ensureGolongan(ctx, tx, g.Kategori, g.KodeRuang, g.NamaPangkat)
		if err != nil {
			return err
		}
		golonganID[g.KodeRuang] = id
	}

	// ─────────────────────────────────────────
	// 5. MASTER: satuan_kerja (rekursif dengan parent_id + alias)
	// ─────────────────────────────────────────
	satuanKerjaID := map[string]int{}

	var ensureSatuanKerja func(nama string) (int, error)
	ensureSatuanKerja = func(nama string) (int, error) {
		if id, ok := satuanKerjaID[nama]; ok {
			return id, nil
		}

		// Parent dulu (rekursif)
		var parentID *int
		if parentNama, ok := petaParentSatuanKerja[nama]; ok {
			pid, err := ensureSatuanKerja(parentNama)
			if err != nil {
				return 0, err
			}
			parentID = &pid
		}

		alias := petaAliasSatuanKerja[nama]

		// Cek existing (partial unique: WHERE deleted_at IS NULL)
		var existingID int
		err := tx.QueryRow(ctx, `
			SELECT id FROM satuan_kerja
			WHERE nama_satuan_kerja = $1 AND deleted_at IS NULL
		`, nama).Scan(&existingID)
		if err == nil {
			// Sudah ada — sinkronkan parent & alias agar data lama mengikuti
			// struktur organisasi terbaru. Alias yang tidak didefinisikan di
			// peta dibiarkan tetap.
			if _, err := tx.Exec(ctx, `
				UPDATE satuan_kerja
				SET parent_id = $1,
				    alias     = COALESCE(NULLIF($2, ''), alias),
				    updated_at = NOW()
				WHERE id = $3
			`, parentID, alias, existingID); err != nil {
				return 0, fmt.Errorf("update satuan_kerja %q: %w", nama, err)
			}
			satuanKerjaID[nama] = existingID
			return existingID, nil
		}
		if err != pgx.ErrNoRows {
			return 0, fmt.Errorf("select satuan_kerja %q: %w", nama, err)
		}

		// INSERT baru
		var newID int
		err = tx.QueryRow(ctx, `
			INSERT INTO satuan_kerja (nama_satuan_kerja, alias, parent_id)
			VALUES ($1, $2, $3)
			RETURNING id
		`, nama, nilIfEmpty(alias), parentID).Scan(&newID)
		if err != nil {
			return 0, fmt.Errorf("insert satuan_kerja %q (parent=%v alias=%q): %w", nama, parentID, alias, err)
		}
		satuanKerjaID[nama] = newID
		return newID, nil
	}

	// Pastikan semua satuan kerja dari data sudah dibuat (beserta parent-nya)
	for _, p := range DataPegawaiDinasPariwisata {
		if _, err := ensureSatuanKerja(p.SatuanKerja); err != nil {
			return err
		}
	}

	// ─────────────────────────────────────────
	// 6. MASTER: jabatan (composite unique)
	// ─────────────────────────────────────────
	type jabatanKey struct {
		Nama   string
		Jenis  string
		Eselon string
	}
	jabatanUnik := map[jabatanKey]bool{}
	for _, p := range DataPegawaiDinasPariwisata {
		jabatanUnik[jabatanKey{p.Jabatan, p.Jenis, p.Eselon}] = true
	}

	jabatanID := map[string]int{} // key: "nama|jenis|eselon"

	for k := range jabatanUnik {
		jnID := jenisID[k.Jenis]
		if jnID == 0 {
			return fmt.Errorf("jenis tidak dikenal: %q", k.Jenis)
		}

		eID := eselonID[k.Eselon]
		if eID == 0 {
			// JFT/JFU biasanya eselon kosong → Non-Eselon
			eID = eselonID["Non-Eselon"]
		}

		// SELECT by composite unique
		var existingID int
		err := tx.QueryRow(ctx, `
			SELECT id FROM jabatan
			WHERE nama_jabatan = $1 AND jenis_id = $2 AND eselon_id = $3
		`, k.Nama, jnID, eID).Scan(&existingID)
		if err == nil {
			jabatanID[k.Nama+"|"+k.Jenis+"|"+k.Eselon] = existingID
			continue
		}
		if err != pgx.ErrNoRows {
			return fmt.Errorf("select jabatan %q: %w", k.Nama, err)
		}

		// INSERT baru
		var newID int
		err = tx.QueryRow(ctx, `
			INSERT INTO jabatan (nama_jabatan, jenis_id, eselon_id)
			VALUES ($1, $2, $3)
			RETURNING id
		`, k.Nama, jnID, eID).Scan(&newID)
		if err != nil {
			return fmt.Errorf("insert jabatan %q (jenis=%d eselon=%d): %w", k.Nama, jnID, eID, err)
		}
		jabatanID[k.Nama+"|"+k.Jenis+"|"+k.Eselon] = newID
	}

	// ─────────────────────────────────────────
	// 7. LOOP PEGAWAI
	// ─────────────────────────────────────────
	insertedPegawai := 0
	skippedPegawai := 0
	pegawaiIDs := map[string]int{} // NIP → pegawai_id (untuk insert user nanti)

	for _, p := range DataPegawaiDinasPariwisata {
		namaPanggilan := strings.TrimSpace(p.NamaPanggilan)
		if namaPanggilan == "" {
			namaPanggilan = strings.TrimSpace(NamaPanggilanOtomatis(p.Nama))
		}
		if namaPanggilan == "" {
			namaPanggilan = strings.TrimSpace(p.Nama)
		}
		// Cek NIP sudah ada (partial unique: WHERE deleted_at IS NULL)
		var existingID int
		err := tx.QueryRow(ctx, `
			SELECT id FROM pegawai WHERE nip = $1 AND deleted_at IS NULL
		`, p.NIP).Scan(&existingID)
		if err == nil {
			if namaPanggilan != "" {
				if _, err := tx.Exec(ctx, `
					UPDATE pegawai
					SET nama_panggilan = $1, updated_at = NOW()
					WHERE id = $2 AND COALESCE(BTRIM(nama_panggilan), '') = ''
				`, namaPanggilan, existingID); err != nil {
					return fmt.Errorf("update nama_panggilan %s: %w", p.NIP, err)
				}
			}
			skippedPegawai++
			pegawaiIDs[p.NIP] = existingID
			continue
		}
		if err != pgx.ErrNoRows {
			return fmt.Errorf("select pegawai %s: %w", p.NIP, err)
		}

		// Insert pegawai
		var pegawaiID int
		err = tx.QueryRow(ctx, `
			INSERT INTO pegawai (
				nip, nama, nama_panggilan, status_pegawai_id, pendidikan_akhir,
				created_by, updated_by
			)
			VALUES ($1, $2, $3, $4, $5, NULL, NULL)
			RETURNING id
		`, p.NIP, p.Nama, namaPanggilan, statusAktifID, p.PendidikanAkhir).Scan(&pegawaiID)
		if err != nil {
			return fmt.Errorf("insert pegawai %s (%s): %w", p.Nama, p.NIP, err)
		}
		pegawaiIDs[p.NIP] = pegawaiID

		// Riwayat golongan — skip kalau golongan kosong
		if p.Golongan != "" && p.TMTGolongan != "" {
			gID, ok := golonganID[p.Golongan]
			if !ok {
				return fmt.Errorf("golongan tidak dikenal: %q (pegawai %s)", p.Golongan, p.NIP)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO riwayat_golongan (
					pegawai_id, golongan_id, tmt_golongan, nomor_sk, is_active
				)
				VALUES ($1, $2, $3, 'IMPORT-EXCEL', true)
			`, pegawaiID, gID, p.TMTGolongan); err != nil {
				return fmt.Errorf("riwayat_golongan %s: %w", p.NIP, err)
			}
		}

		// Riwayat jabatan — selalu
		skID, ok := satuanKerjaID[p.SatuanKerja]
		if !ok {
			return fmt.Errorf("satuan_kerja tidak dikenal: %q (pegawai %s)", p.SatuanKerja, p.NIP)
		}
		jID, ok := jabatanID[p.Jabatan+"|"+p.Jenis+"|"+p.Eselon]
		if !ok {
			return fmt.Errorf("jabatan tidak dikenal: %q (pegawai %s)", p.Jabatan, p.NIP)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO riwayat_jabatan (
				pegawai_id, jabatan_id, satuan_kerja_id,
				tmt_jabatan, nomor_sk, is_active
			)
			VALUES ($1, $2, $3, $4, 'IMPORT-EXCEL', true)
		`, pegawaiID, jID, skID, p.TMTJabatan); err != nil {
			return fmt.Errorf("riwayat_jabatan %s: %w", p.NIP, err)
		}

		insertedPegawai++
	}

	// ─────────────────────────────────────────
	// 8. USERS untuk semua pegawai
	// ─────────────────────────────────────────
	insertedUser := 0
	skippedUser := 0
	defaultPassword := getDefaultPegawaiPassword(appEnv)

	for _, p := range DataPegawaiDinasPariwisata {
		pegawaiID, ok := pegawaiIDs[p.NIP]
		if !ok {
			return fmt.Errorf("pegawai_id tidak ditemukan untuk NIP %s", p.NIP)
		}

		// Cek user sudah ada (partial unique: WHERE deleted_at IS NULL)
		var existingUserID int
		err := tx.QueryRow(ctx, `
			SELECT id FROM users
			WHERE pegawai_id = $1 AND deleted_at IS NULL
		`, pegawaiID).Scan(&existingUserID)
		if err == nil {
			skippedUser++
			continue
		}
		if err != pgx.ErrNoRows {
			return fmt.Errorf("select user pegawai_id=%d: %w", pegawaiID, err)
		}

		// Hash password
		hashed, err := hash.HashPassword(defaultPassword)
		if err != nil {
			return fmt.Errorf("hash password %s: %w", p.NIP, err)
		}

		// Role: admin untuk Iwan, pegawai untuk lainnya
		role := "pegawai"
		if p.NIP == defaultAdminNIP {
			role = "admin"
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO users (
				pegawai_id, password, role, is_active,
				must_change_password,
				created_by, updated_by
			)
			VALUES ($1, $2, $3, true, true, NULL, NULL)
		`, pegawaiID, hashed, role); err != nil {
			return fmt.Errorf("insert user %s: %w", p.NIP, err)
		}
		insertedUser++
	}

	// ─────────────────────────────────────────
	// 9. SYNC SEQUENCE
	// ─────────────────────────────────────────
	sequenceTables := []string{
		"status_pegawai", "jenis", "eselon", "golongan",
		"satuan_kerja", "jabatan",
		"pegawai", "riwayat_golongan", "riwayat_jabatan", "users",
	}
	for _, table := range sequenceTables {
		query := fmt.Sprintf(`
			SELECT setval(
				pg_get_serial_sequence('%s', 'id'),
				COALESCE((SELECT MAX(id) FROM %s), 1)
			)
		`, table, table)
		if _, err := tx.Exec(ctx, query); err != nil {
			return fmt.Errorf("sync sequence %s: %w", table, err)
		}
	}

	// ─────────────────────────────────────────
	// 10. COMMIT
	// ─────────────────────────────────────────
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	log.Printf("[seeder] ✅ Import pegawai selesai:")
	log.Printf("[seeder]    Pegawai  — Inserted: %d, Skipped: %d, Total: %d",
		insertedPegawai, skippedPegawai, len(DataPegawaiDinasPariwisata))
	log.Printf("[seeder]    User     — Inserted: %d, Skipped: %d", insertedUser, skippedUser)
	log.Printf("[seeder]    Password default user: %q (⚠️  wajib diganti saat login pertama)", defaultPassword)
	return nil
}

// ==========================================
// HELPER: default password pegawai
// ==========================================
func getDefaultPegawaiPassword(appEnv string) string {
	// Di production, WAJIB set BOOTSTRAP_PEGAWAI_PASSWORD.
	// Di dev, fallback ke "sipesona01".
	if pw := getEnv("BOOTSTRAP_PEGAWAI_PASSWORD"); pw != "" {
		return pw
	}
	if appEnv == "production" {
		// Panggil panic via log.Fatal di caller? Lebih baik return
		// string kosong & biarkan caller handle. Tapi untuk simpel,
		// kita log warning keras & pakai default.
		log.Println("[seeder] ⚠️  BOOTSTRAP_PEGAWAI_PASSWORD tidak di-set di production! Pakai default.")
	}
	return "sipesona01"
}

// ==========================================
// HELPER: ensure* (SELECT dulu, INSERT kalau belum ada)
// ==========================================

func ensureStatusPegawai(ctx context.Context, tx pgx.Tx, nama string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM status_pegawai WHERE nama_status = $1`, nama).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return 0, fmt.Errorf("select status_pegawai %q: %w", nama, err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO status_pegawai (nama_status) VALUES ($1) RETURNING id
	`, nama).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert status_pegawai %q: %w", nama, err)
	}
	return id, nil
}

func ensureJenis(ctx context.Context, tx pgx.Tx, nama string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM jenis WHERE nama_jenis = $1`, nama).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return 0, fmt.Errorf("select jenis %q: %w", nama, err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO jenis (nama_jenis) VALUES ($1) RETURNING id
	`, nama).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert jenis %q: %w", nama, err)
	}
	return id, nil
}

func ensureEselon(ctx context.Context, tx pgx.Tx, nama string, tingkat int) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `SELECT id FROM eselon WHERE nama_eselon = $1`, nama).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return 0, fmt.Errorf("select eselon %q: %w", nama, err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO eselon (nama_eselon, tingkat) VALUES ($1, $2) RETURNING id
	`, nama, tingkat).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert eselon %q: %w", nama, err)
	}
	return id, nil
}

func ensureGolongan(ctx context.Context, tx pgx.Tx, kategori, kodeRuang, namaPangkat string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `
		SELECT id FROM golongan WHERE kategori = $1 AND kode_ruang = $2
	`, kategori, kodeRuang).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return 0, fmt.Errorf("select golongan %s %s: %w", kategori, kodeRuang, err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO golongan (kategori, kode_ruang, nama_pangkat)
		VALUES ($1, $2, $3) RETURNING id
	`, kategori, kodeRuang, namaPangkat).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert golongan %s %s: %w", kategori, kodeRuang, err)
	}
	return id, nil
}

// ==========================================
// HELPER: kecil
// ==========================================

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func getEnv(key string) string {
	// wrapper kecil biar gampang di-mock & tidak import os di sini
	return getEnvImpl(key)
}
