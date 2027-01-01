package seeder

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"si-pesona-backend/internal/utils/hash"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMinimalAdminNIP  = "199001012020011001"
	defaultMinimalAdminNama = "Administrator"
)

// SeedMinimal menyiapkan instalasi white-label: admin awal + master netral.
// Pengaturan instansi hanya dinetralkan bila masih persis default migrasi
// (belum pernah diubah admin), sehingga aman dijalankan ulang/idempotent.
func SeedMinimal(ctx context.Context, db *pgxpool.Pool, appEnv string) error {
	if err := neutralizeDefaultInstansi(ctx, db); err != nil {
		return err
	}

	var adminExists bool
	if err := db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM users
			WHERE role = 'admin' AND deleted_at IS NULL
		)
	`).Scan(&adminExists); err != nil {
		return fmt.Errorf("gagal cek admin existing: %w", err)
	}
	if adminExists {
		log.Println("[seeder] Admin sudah ada, skip bootstrap minimal.")
		return nil
	}

	nip := strings.TrimSpace(getEnv("BOOTSTRAP_ADMIN_NIP"))
	if nip == "" {
		nip = defaultMinimalAdminNIP
	}
	if !isAllDigits(nip) {
		return fmt.Errorf("BOOTSTRAP_ADMIN_NIP harus hanya digit, got: %q", nip)
	}
	nama := strings.TrimSpace(getEnv("BOOTSTRAP_ADMIN_NAMA"))
	if nama == "" {
		nama = defaultMinimalAdminNama
	}
	password := getEnv("BOOTSTRAP_ADMIN_PASSWORD")
	if password == "" {
		if strings.EqualFold(appEnv, "production") {
			return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD wajib di-set di production")
		}
		password = defaultAdminPassword
		log.Println("[seeder] ⚠️  Pakai password default (dev). Set BOOTSTRAP_ADMIN_PASSWORD di production!")
	}
	hashed, err := hash.HashPassword(password)
	if err != nil {
		return fmt.Errorf("gagal hash password: %w", err)
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	statusID, err := ensureStatusPegawai(ctx, tx, "Aktif")
	if err != nil {
		return err
	}
	jenisID, err := ensureJenis(ctx, tx, "Struktural")
	if err != nil {
		return err
	}
	eselonID, err := ensureEselon(ctx, tx, "JPT Pratama", 1)
	if err != nil {
		return err
	}
	golonganID, err := ensureGolongan(ctx, tx, "PNS", "III/a", "Penata Muda")
	if err != nil {
		return err
	}

	var satkerID int
	if err := tx.QueryRow(ctx, `
		SELECT id FROM satuan_kerja WHERE nama_satuan_kerja = 'Instansi' AND deleted_at IS NULL
	`).Scan(&satkerID); err != nil {
		if err != pgx.ErrNoRows {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO satuan_kerja (nama_satuan_kerja, alias) VALUES ('Instansi', 'INSTANSI') RETURNING id
		`).Scan(&satkerID); err != nil {
			return fmt.Errorf("insert satuan_kerja netral: %w", err)
		}
	}

	var jabatanID int
	if err := tx.QueryRow(ctx, `
		SELECT id FROM jabatan WHERE nama_jabatan = 'Kepala Instansi' AND jenis_id = $1 AND eselon_id = $2
	`, jenisID, eselonID).Scan(&jabatanID); err != nil {
		if err != pgx.ErrNoRows {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO jabatan (nama_jabatan, jenis_id, eselon_id)
			VALUES ('Kepala Instansi', $1, $2) RETURNING id
		`, jenisID, eselonID).Scan(&jabatanID); err != nil {
			return fmt.Errorf("insert jabatan netral: %w", err)
		}
	}

	var pegawaiID int
	if err := tx.QueryRow(ctx, `
		INSERT INTO pegawai (nip, nama, status_pegawai_id, pendidikan_akhir)
		VALUES ($1, $2, $3, '')
		RETURNING id
	`, nip, nama, statusID).Scan(&pegawaiID); err != nil {
		return fmt.Errorf("insert pegawai admin minimal: %w", err)
	}
	tmt := time.Now().Format("2006-01-02")
	if _, err := tx.Exec(ctx, `
		INSERT INTO riwayat_golongan (pegawai_id, golongan_id, tmt_golongan, nomor_sk, is_active)
		VALUES ($1, $2, $3, 'BOOTSTRAP', true)
	`, pegawaiID, golonganID, tmt); err != nil {
		return fmt.Errorf("insert riwayat_golongan minimal: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO riwayat_jabatan (pegawai_id, jabatan_id, satuan_kerja_id, tmt_jabatan, nomor_sk, is_active)
		VALUES ($1, $2, $3, $4, 'BOOTSTRAP', true)
	`, pegawaiID, jabatanID, satkerID, tmt); err != nil {
		return fmt.Errorf("insert riwayat_jabatan minimal: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO users (pegawai_id, password, role, is_active, must_change_password)
		VALUES ($1, $2, 'admin', true, true)
	`, pegawaiID, hashed); err != nil {
		return fmt.Errorf("insert user admin minimal: %w", err)
	}

	tables := []string{
		"status_pegawai", "jenis", "eselon", "golongan", "satuan_kerja", "jabatan",
		"pegawai", "riwayat_golongan", "riwayat_jabatan", "users",
	}
	for _, table := range tables {
		query := fmt.Sprintf(`
			SELECT setval(pg_get_serial_sequence('%s', 'id'), COALESCE((SELECT MAX(id) FROM %s), 1))
		`, table, table)
		if _, err := tx.Exec(ctx, query); err != nil {
			return fmt.Errorf("gagal sync sequence %s: %w", table, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Printf("[seeder] ✅ Admin minimal dibuat: %s (%s)", nama, nip)
	return nil
}

func neutralizeDefaultInstansi(ctx context.Context, db *pgxpool.Pool) error {
	tag, err := db.Exec(ctx, `
		UPDATE pengaturan_instansi
		SET pemprov = '',
		    dinas = '',
		    alamat = '',
		    telepon = '',
		    website = '',
		    email = '',
		    kota = '',
		    kode_klasifikasi_surat = '',
		    kode_instansi_surat = '',
		    pejabat_atas_jabatan = '',
		    pejabat_atas_nama = '',
		    pejabat_atas_nip = '',
		    formulir_kepada = '',
		    formulir_cq = '',
		    formulir_kota_tujuan = '',
		    logo_path = '',
		    logo_mime = '',
		    logo_updated_at = NULL,
		    updated_at = NOW()
		WHERE id = 1
		  AND pemprov = 'PEMERINTAH PROVINSI KALIMANTAN SELATAN'
		  AND dinas = 'DINAS PARIWISATA'
		  AND alamat IN (
		    'Jalan Jend. Ahmad Yani KM 7,5 Kertak Hanyar Kab. Banjar 70654',
		    'Jalan Jenderal Ahmad Yani Km. 7,5 Kertak Hanyar, Kab. Banjar 70654'
		  )
		  AND telepon = '(0511) 6795599'
		  AND website = 'http://dispar.kalselprov.go.id'
		  AND email IN ('disparkalselprov@gmail.com', 'disparprovkalsel@gmail.com')
		  AND kota = 'Kertak Hanyar'
		  AND kode_klasifikasi_surat = '800.1.11.4'
		  AND kode_instansi_surat IN ('Dispar', 'DISPAR')
		  AND pejabat_atas_jabatan = 'Gubernur Kalimantan Selatan / Sekretaris Daerah'
		  AND pejabat_atas_nama = ''
		  AND pejabat_atas_nip = ''
		  AND formulir_kepada = 'Yth. GUBERNUR KALIMANTAN SELATAN'
		  AND formulir_cq = 'Cq. Kepala BKD Prov. Kalsel'
		  AND formulir_kota_tujuan = 'Banjarbaru'
		  AND logo_path = 'default-kalsel.png'
		  AND logo_mime = 'image/png'
	`)
	if err != nil {
		return fmt.Errorf("gagal menetralkan pengaturan instansi default: %w", err)
	}
	if tag.RowsAffected() > 0 {
		log.Println("[seeder] Pengaturan instansi default dinetralkan.")
	}
	return nil
}

// SeedDemoInstansi mengisi identitas demo Dinas Pariwisata Kalsel.
func SeedDemoInstansi(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		INSERT INTO pengaturan_instansi (
			id, pemprov, dinas, alamat, telepon, website, email, kota,
			kode_klasifikasi_surat, kode_instansi_surat,
			pejabat_atas_jabatan, pejabat_atas_nama, pejabat_atas_nip,
			formulir_kepada, formulir_cq, formulir_kota_tujuan,
			logo_path, logo_mime, logo_updated_at, updated_at
		) VALUES (
			1,
			'PEMERINTAH PROVINSI KALIMANTAN SELATAN',
			'DINAS PARIWISATA',
			'Jalan Jenderal Ahmad Yani Km. 7,5 Kertak Hanyar, Kab. Banjar 70654',
			'(0511) 6795599',
			'http://dispar.kalselprov.go.id',
			'disparprovkalsel@gmail.com',
			'Kertak Hanyar',
			'800.1.11.4',
			'DISPAR',
			'Gubernur Kalimantan Selatan / Sekretaris Daerah',
			'',
			'',
			'Yth. GUBERNUR KALIMANTAN SELATAN',
			'Cq. Kepala BKD Prov. Kalsel',
			'Banjarbaru',
			'default-kalsel.png',
			'image/png',
			NOW(),
			NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			pemprov = EXCLUDED.pemprov,
			dinas = EXCLUDED.dinas,
			alamat = EXCLUDED.alamat,
			telepon = EXCLUDED.telepon,
			website = EXCLUDED.website,
			email = EXCLUDED.email,
			kota = EXCLUDED.kota,
			kode_klasifikasi_surat = EXCLUDED.kode_klasifikasi_surat,
			kode_instansi_surat = EXCLUDED.kode_instansi_surat,
			pejabat_atas_jabatan = EXCLUDED.pejabat_atas_jabatan,
			pejabat_atas_nama = EXCLUDED.pejabat_atas_nama,
			pejabat_atas_nip = EXCLUDED.pejabat_atas_nip,
			formulir_kepada = EXCLUDED.formulir_kepada,
			formulir_cq = EXCLUDED.formulir_cq,
			formulir_kota_tujuan = EXCLUDED.formulir_kota_tujuan,
			logo_path = EXCLUDED.logo_path,
			logo_mime = EXCLUDED.logo_mime,
			logo_updated_at = EXCLUDED.logo_updated_at,
			updated_at = NOW()
	`)
	if err != nil {
		return fmt.Errorf("gagal mengisi pengaturan instansi demo: %w", err)
	}
	log.Println("[seeder] Pengaturan instansi demo Dinas Pariwisata Kalsel diisi.")
	return nil
}
