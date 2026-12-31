package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
)

// ErrNomorSuratDuplikat menandai nomor surat keluar manual yang sudah dipakai
// pada buku surat_keluar.
var ErrNomorSuratDuplikat = errors.New("nomor surat keluar sudah digunakan")

func findJenisSuratTx(ctx context.Context, db queryRower, kode string) (*entity.JenisSurat, error) {
	kode = strings.ToLower(strings.TrimSpace(kode))
	return scanJenisSurat(db.QueryRow(ctx, jenisSuratSelect+` WHERE kode = $1`, kode))
}

func resolveKodeInstansiIntegrasi(jenis *entity.JenisSurat, input string) string {
	if jenis != nil && jenis.KodeInstansiOverride != nil {
		if v := strings.TrimSpace(*jenis.KodeInstansiOverride); v != "" {
			return v
		}
	}
	return strings.TrimSpace(input)
}

func resolveKodeKlasifikasiIntegrasi(jenis *entity.JenisSurat, input, fallback string) string {
	if v := strings.TrimSpace(input); v != "" {
		return v
	}
	if jenis != nil {
		if v := strings.TrimSpace(jenis.KodeKlasifikasiDefault); v != "" {
			return v
		}
	}
	return strings.TrimSpace(fallback)
}

func formatNomorSuratIntegrasi(jenis *entity.JenisSurat, kodeKlasifikasi, kodeInstansi, urut string, tahun int, sisipan string) string {
	if jenis == nil || strings.TrimSpace(urut) == "" {
		return ""
	}
	template := strings.TrimSpace(jenis.FormatTemplate)
	if template == "" {
		template = "{klasifikasi}/{urut}/{instansi}/{tahun}"
	}
	result := strings.NewReplacer(
		"{klasifikasi}", strings.TrimSpace(kodeKlasifikasi),
		"{urut}", strings.TrimSpace(urut),
		"{instansi}", strings.TrimSpace(kodeInstansi),
		"{tahun}", strconv.Itoa(tahun),
		"{sisipan}", strings.TrimSpace(sisipan),
	).Replace(template)
	parts := strings.Split(result, "/")
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			clean = append(clean, v)
		}
	}
	return strings.Join(clean, "/")
}

func effectiveNomorAwal(jenis *entity.JenisSurat, override int) int {
	awal := 1
	if jenis != nil && jenis.NomorAwal > awal {
		awal = jenis.NomorAwal
	}
	if override > awal {
		awal = override
	}
	return awal
}

func findLinkedNomorSuratIDTx(ctx context.Context, tx pgx.Tx, nsID *int64, sourceType string, sourceID int64) (int64, error) {
	if nsID != nil && *nsID > 0 {
		var id int64
		err := tx.QueryRow(ctx, `SELECT id FROM nomor_surat WHERE id = $1 AND deleted_at IS NULL`, *nsID).Scan(&id)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return 0, err
		}
	}
	var id int64
	err := tx.QueryRow(ctx, `
		SELECT id FROM nomor_surat
		WHERE source_type = $1 AND source_id = $2 AND deleted_at IS NULL
		ORDER BY id ASC LIMIT 1
	`, sourceType, sourceID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// ==========================================
// Integrasi nomor_surat untuk SPT
// ==========================================

type sptNomorPlan struct {
	JenisID         int64
	JenisKode       string
	Tahun           int
	NomorUrut       int
	KodeKlasifikasi string
	KodeInstansi    string
	NomorLengkap    string
	CreatedBy       *int
}

func allocateNomorSptTx(ctx context.Context, tx pgx.Tx, surat *entity.SuratTugas, opts SuratTugasCreateOptions) (*sptNomorPlan, error) {
	jenis, err := findJenisSuratTx(ctx, tx, "spt")
	if err != nil {
		return nil, err
	}
	if err := lockNomorSurat(ctx, tx, jenis.Kode, surat.TahunSurat); err != nil {
		return nil, err
	}
	nomorAwal := effectiveNomorAwal(jenis, opts.NomorAwal)
	urut, err := peekNextNomor(ctx, tx, jenis.ID, surat.TahunSurat, "", nomorAwal)
	if err != nil {
		return nil, err
	}
	kodeInstansi := resolveKodeInstansiIntegrasi(jenis, opts.KodeInstansi)
	kodeKlasifikasi := resolveKodeKlasifikasiIntegrasi(jenis, surat.KodeKlasifikasiSPT, "")
	nomor := ""
	if opts.FormatNomor != nil && !opts.IntegrasiNomorSurat {
		nomor = opts.FormatNomor(urut, surat.TahunSurat)
	}
	if nomor == "" {
		nomor = formatNomorSuratIntegrasi(jenis, kodeKlasifikasi, kodeInstansi, strconv.Itoa(urut), surat.TahunSurat, "")
	}
	surat.NomorUrut = &urut
	surat.NomorSurat = &nomor
	return &sptNomorPlan{
		JenisID:         jenis.ID,
		JenisKode:       jenis.Kode,
		Tahun:           surat.TahunSurat,
		NomorUrut:       urut,
		KodeKlasifikasi: kodeKlasifikasi,
		KodeInstansi:    kodeInstansi,
		NomorLengkap:    nomor,
		CreatedBy:       surat.CreatedBy,
	}, nil
}

func insertNomorSuratSptTx(ctx context.Context, tx pgx.Tx, surat *entity.SuratTugas, plan *sptNomorPlan) (int64, error) {
	status := "draft"
	if surat.NomorUrut != nil || (surat.NomorSurat != nil && strings.TrimSpace(*surat.NomorSurat) != "") {
		status = "terbit"
	}
	pengaju := ""
	if surat.PengajuNama != nil {
		pengaju = *surat.PengajuNama
	}
	var createdBy any
	if plan.CreatedBy != nil {
		createdBy = *plan.CreatedBy
	}
	var nsID int64
	err := tx.QueryRow(ctx, `
		INSERT INTO nomor_surat (
			jenis_id, tahun, nomor_urut, nomor_sisipan,
			kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
			perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
			source_type, source_id, status, alasan_batal,
			created_by, updated_by
		) VALUES (
			$1, $2, $3, NULL,
			$4, $5, $6, $7,
			$8, '', $9, $10, '',
			'surat_tugas', $11, $12, '',
			$13, $13
		)
		RETURNING id
	`, plan.JenisID, plan.Tahun, plan.NomorUrut,
		plan.KodeKlasifikasi, plan.KodeInstansi, plan.NomorLengkap, surat.TanggalSurat,
		surat.Perihal, surat.PengajuPegawaiID, pengaju,
		surat.ID, status, createdBy).Scan(&nsID)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE surat_tugas SET nomor_surat_id = $1 WHERE id = $2`, nsID, surat.ID); err != nil {
		return 0, err
	}
	surat.NomorSuratID = &nsID
	return nsID, nil
}

func syncNomorSuratSptTx(ctx context.Context, tx pgx.Tx, surat *entity.SuratTugas, opts SuratTugasCreateOptions, allocated *sptNomorPlan) error {
	linkedID, err := findLinkedNomorSuratIDTx(ctx, tx, surat.NomorSuratID, "surat_tugas", surat.ID)
	if err != nil {
		return err
	}
	pengaju := ""
	if surat.PengajuNama != nil {
		pengaju = *surat.PengajuNama
	}
	var updatedBy any
	if surat.UpdatedBy != nil {
		updatedBy = *surat.UpdatedBy
	}
	if linkedID > 0 {
		if allocated != nil {
			_, err = tx.Exec(ctx, `
				UPDATE nomor_surat SET
					tahun = $1,
					nomor_urut = $2,
					kode_klasifikasi = $3,
					kode_instansi = $4,
					nomor_lengkap = $5,
					tanggal_surat = $6,
					perihal = $7,
					pengaju_pegawai_id = $8,
					pengaju_nama = $9,
					status = 'terbit',
					updated_by = $10,
					updated_at = NOW()
				WHERE id = $11 AND deleted_at IS NULL
			`, allocated.Tahun, allocated.NomorUrut, allocated.KodeKlasifikasi,
				allocated.KodeInstansi, allocated.NomorLengkap, surat.TanggalSurat,
				surat.Perihal, surat.PengajuPegawaiID, pengaju, updatedBy, linkedID)
		} else {
			kodeInstansi := resolveKodeInstansiIntegrasi(nil, opts.KodeInstansi)
			nomorLengkap := ""
			if surat.NomorSurat != nil {
				nomorLengkap = strings.TrimSpace(*surat.NomorSurat)
			}
			_, err = tx.Exec(ctx, `
				UPDATE nomor_surat SET
					kode_klasifikasi = $1,
					kode_instansi = COALESCE(NULLIF(BTRIM(kode_instansi), ''), $2),
					nomor_lengkap = COALESCE(NULLIF($3, ''), nomor_lengkap),
					tanggal_surat = $4,
					perihal = $5,
					pengaju_pegawai_id = $6,
					pengaju_nama = $7,
					updated_by = $8,
					updated_at = NOW()
				WHERE id = $9 AND deleted_at IS NULL
			`, surat.KodeKlasifikasiSPT, kodeInstansi, nomorLengkap,
				surat.TanggalSurat, surat.Perihal, surat.PengajuPegawaiID, pengaju, updatedBy, linkedID)
		}
		if err != nil {
			return err
		}
		surat.NomorSuratID = &linkedID
		return nil
	}

	// Baris surat_tugas lama belum memiliki tautan ke nomor_surat.
	jenis, jenisErr := findJenisSuratTx(ctx, tx, "spt")
	if jenisErr != nil {
		return jenisErr
	}
	kodeInstansi := resolveKodeInstansiIntegrasi(jenis, opts.KodeInstansi)
	kodeKlasifikasi := resolveKodeKlasifikasiIntegrasi(jenis, surat.KodeKlasifikasiSPT, "")
	var nomorUrut int
	if allocated != nil {
		nomorUrut = allocated.NomorUrut
		kodeKlasifikasi = allocated.KodeKlasifikasi
		kodeInstansi = allocated.KodeInstansi
	} else if surat.NomorUrut != nil {
		nomorUrut = *surat.NomorUrut
	}
	var urutPtr *int
	if nomorUrut > 0 {
		urutPtr = &nomorUrut
	}
	nomorLengkap := ""
	if surat.NomorSurat != nil {
		nomorLengkap = strings.TrimSpace(*surat.NomorSurat)
	}
	if nomorLengkap == "" && urutPtr != nil {
		nomorLengkap = formatNomorSuratIntegrasi(jenis, kodeKlasifikasi, kodeInstansi, strconv.Itoa(nomorUrut), surat.TahunSurat, "")
	}
	plan := &sptNomorPlan{
		JenisID:         jenis.ID,
		JenisKode:       jenis.Kode,
		Tahun:           surat.TahunSurat,
		KodeKlasifikasi: kodeKlasifikasi,
		KodeInstansi:    kodeInstansi,
		NomorLengkap:    nomorLengkap,
		CreatedBy:       surat.UpdatedBy,
	}
	if plan.CreatedBy == nil {
		plan.CreatedBy = surat.CreatedBy
	}
	// Insert manual di sini agar nomor_urut lama tetap dipertahankan apa adanya.
	status := "draft"
	if urutPtr != nil {
		status = "terbit"
	}
	var createdBy any
	if plan.CreatedBy != nil {
		createdBy = *plan.CreatedBy
	}
	var nsID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO nomor_surat (
			jenis_id, tahun, nomor_urut, nomor_sisipan,
			kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
			perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
			source_type, source_id, status, alasan_batal,
			created_by, updated_by
		) VALUES (
			$1, $2, $3, NULL,
			$4, $5, $6, $7,
			$8, '', $9, $10, '',
			'surat_tugas', $11, $12, '',
			$13, $13
		)
		RETURNING id
	`, plan.JenisID, plan.Tahun, urutPtr,
		plan.KodeKlasifikasi, plan.KodeInstansi, plan.NomorLengkap, surat.TanggalSurat,
		surat.Perihal, surat.PengajuPegawaiID, pengaju,
		surat.ID, status, createdBy).Scan(&nsID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE surat_tugas SET nomor_surat_id = $1 WHERE id = $2`, nsID, surat.ID); err != nil {
		return err
	}
	surat.NomorSuratID = &nsID
	return nil
}

func cancelNomorSuratSumberTx(ctx context.Context, tx pgx.Tx, nsID *int64, sourceType string, sourceID int64, alasan string, updatedBy int) error {
	var err error
	if nsID != nil && *nsID > 0 {
		_, err = tx.Exec(ctx, `
			UPDATE nomor_surat SET
				status = 'batal',
				alasan_batal = CASE WHEN BTRIM(alasan_batal) = '' THEN $1 ELSE alasan_batal END,
				updated_by = COALESCE(NULLIF($2, 0), updated_by),
				updated_at = NOW()
			WHERE deleted_at IS NULL AND status <> 'batal'
			  AND (id = $3 OR (source_type = $4 AND source_id = $5))
		`, alasan, updatedBy, *nsID, sourceType, sourceID)
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE nomor_surat SET
			status = 'batal',
			alasan_batal = CASE WHEN BTRIM(alasan_batal) = '' THEN $1 ELSE alasan_batal END,
			updated_by = COALESCE(NULLIF($2, 0), updated_by),
			updated_at = NOW()
		WHERE deleted_at IS NULL AND status <> 'batal'
		  AND source_type = $3 AND source_id = $4
	`, alasan, updatedBy, sourceType, sourceID)
	return err
}

// ==========================================
// Integrasi nomor_surat untuk pengajuan_cuti
// ==========================================

type cutiNomorPlan struct {
	JenisID         int64
	Tahun           int
	NomorUrut       *int
	KodeKlasifikasi string
	KodeInstansi    string
	NomorLengkap    string
	Perihal         string
	PengajuID       int
	PengajuNama     string
	Status          string
	AlasanBatal     string
	CreatedBy       *int
	Skip            bool
}

func parseNomorUrutCuti(raw string) *int {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 9 {
		return nil
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return nil
		}
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 || v > 2147483647 {
		return nil
	}
	return &v
}

func namaPegawaiCutiTx(ctx context.Context, tx pgx.Tx, pegawaiID int) (string, error) {
	var nama string
	err := tx.QueryRow(ctx, `SELECT COALESCE(nama, '') FROM pegawai WHERE id = $1`, pegawaiID).Scan(&nama)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return strings.TrimSpace(nama), err
}

func perihalCuti(nama string) string {
	if strings.TrimSpace(nama) == "" {
		return "Surat Izin Cuti"
	}
	return "Surat Izin Cuti - " + strings.TrimSpace(nama)
}

func validateNomorSuratCutiUnikTx(ctx context.Context, tx pgx.Tx, jenisID int64, tahun int, raw string, urut *int, excludeID int64) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var exists bool
	var err error
	if urut != nil {
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM nomor_surat
				WHERE jenis_id = $1
				  AND tahun = $2
				  AND deleted_at IS NULL
				  AND ($3 = 0 OR id <> $3)
				  AND (
					(nomor_urut = $4 AND COALESCE(nomor_sisipan, '') = '')
					OR nomor_lengkap = $5
				  )
			)
		`, jenisID, tahun, excludeID, *urut, raw).Scan(&exists)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM nomor_surat
				WHERE jenis_id = $1
				  AND tahun = $2
				  AND deleted_at IS NULL
				  AND ($3 = 0 OR id <> $3)
				  AND nomor_lengkap = $4
			)
		`, jenisID, tahun, excludeID, raw).Scan(&exists)
	}
	if err != nil {
		return err
	}
	if exists {
		return ErrNomorSuratDuplikat
	}
	return nil
}

func prepareNomorSuratCutiBaruTx(ctx context.Context, tx pgx.Tx, p *entity.PengajuanCuti) (*cutiNomorPlan, error) {
	tahun := normalizeTahunSurat(p)
	p.TahunSurat = tahun

	jenis, err := findJenisSuratTx(ctx, tx, "surat_keluar")
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := lockNomorSurat(ctx, tx, jenis.Kode, tahun); err != nil {
		return nil, err
	}

	fallbackKlas := ""
	fallbackInst := ""
	if p.KodeKlasifikasiSurat == "" || p.NamaInstansi == "" {
		_ = tx.QueryRow(ctx, `
			SELECT COALESCE(BTRIM(kode_klasifikasi_surat), ''), COALESCE(BTRIM(kode_instansi_surat), '')
			FROM pengaturan_instansi WHERE id = 1
		`).Scan(&fallbackKlas, &fallbackInst)
	}
	kodeKlas := resolveKodeKlasifikasiIntegrasi(jenis, p.KodeKlasifikasiSurat, fallbackKlas)
	kodeInst := resolveKodeInstansiIntegrasi(jenis, p.NamaInstansi)
	if kodeInst == "" {
		kodeInst = strings.ToUpper(strings.TrimSpace(fallbackInst))
	}
	if kodeInst == "" {
		kodeInst = strings.ToUpper(strings.TrimSpace(p.NamaInstansi))
	}
	p.KodeKlasifikasiSurat = kodeKlas
	if strings.TrimSpace(p.NamaInstansi) == "" {
		p.NamaInstansi = kodeInst
	} else {
		kodeInst = strings.TrimSpace(p.NamaInstansi)
	}

	raw := strings.TrimSpace(p.NomorSuratKeluar)
	var nomorUrut *int
	nomorLengkap := ""
	status := "terbit"
	if p.Status == "dibatalkan" {
		status = "batal"
	}

	if raw != "" {
		parsed := parseNomorUrutCuti(raw)
		if err := validateNomorSuratCutiUnikTx(ctx, tx, jenis.ID, tahun, raw, parsed, 0); err != nil {
			return nil, err
		}
		nomorUrut = parsed
		if parsed != nil {
			nomorLengkap = formatNomorSuratIntegrasi(jenis, kodeKlas, kodeInst, raw, tahun, "")
		} else {
			nomorLengkap = raw
		}
	} else {
		if jenis.ModePenomoran != "auto" {
			nama, err := namaPegawaiCutiTx(ctx, tx, p.PegawaiID)
			if err != nil {
				return nil, err
			}
			return &cutiNomorPlan{
				JenisID:         jenis.ID,
				Tahun:           tahun,
				KodeKlasifikasi: kodeKlas,
				KodeInstansi:    kodeInst,
				Perihal:         perihalCuti(nama),
				PengajuID:       p.PegawaiID,
				PengajuNama:     nama,
				Status:          status,
				CreatedBy:       p.CreatedBy,
				Skip:            true,
			}, nil
		}
		urut, err := peekNextNomor(ctx, tx, jenis.ID, tahun, "", jenis.NomorAwal)
		if err != nil {
			return nil, err
		}
		p.NomorSuratKeluar = strconv.Itoa(urut)
		nomorUrut = &urut
		nomorLengkap = formatNomorSuratIntegrasi(jenis, kodeKlas, kodeInst, strconv.Itoa(urut), tahun, "")
	}

	nama, err := namaPegawaiCutiTx(ctx, tx, p.PegawaiID)
	if err != nil {
		return nil, err
	}
	plan := &cutiNomorPlan{
		JenisID:         jenis.ID,
		Tahun:           tahun,
		NomorUrut:       nomorUrut,
		KodeKlasifikasi: kodeKlas,
		KodeInstansi:    kodeInst,
		NomorLengkap:    nomorLengkap,
		Perihal:         perihalCuti(nama),
		PengajuID:       p.PegawaiID,
		PengajuNama:     nama,
		Status:          status,
		CreatedBy:       p.CreatedBy,
	}
	if status == "batal" {
		plan.AlasanBatal = "Pengajuan cuti dibatalkan"
	}
	return plan, nil
}

func insertNomorSuratCutiTx(ctx context.Context, tx pgx.Tx, p *entity.PengajuanCuti, plan *cutiNomorPlan) error {
	if plan == nil || plan.Skip {
		return nil
	}
	var createdBy any
	if plan.CreatedBy != nil {
		createdBy = *plan.CreatedBy
	}
	var nsID int64
	err := tx.QueryRow(ctx, `
		INSERT INTO nomor_surat (
			jenis_id, tahun, nomor_urut, nomor_sisipan,
			kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
			perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
			source_type, source_id, status, alasan_batal,
			created_by, updated_by
		) VALUES (
			$1, $2, $3, NULL,
			$4, $5, $6, $7,
			$8, '', $9, $10, '',
			'pengajuan_cuti', $11, $12, $13,
			$14, $14
		)
		RETURNING id
	`, plan.JenisID, plan.Tahun, plan.NomorUrut,
		plan.KodeKlasifikasi, plan.KodeInstansi, plan.NomorLengkap, p.TanggalSurat,
		plan.Perihal, plan.PengajuID, plan.PengajuNama,
		p.ID, plan.Status, plan.AlasanBatal, createdBy).Scan(&nsID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE pengajuan_cuti SET nomor_surat_id = $1 WHERE id = $2`, nsID, p.ID); err != nil {
		return err
	}
	p.NomorSuratID = &nsID
	return nil
}

type cutiNomorTersimpan struct {
	ID              int64
	Status          string
	NomorUrut       *int
	NomorLengkap    string
	KodeKlasifikasi string
	KodeInstansi    string
}

func syncNomorSuratCutiUpdateTx(ctx context.Context, tx pgx.Tx, p *entity.PengajuanCuti) error {
	linkedID, err := findLinkedNomorSuratIDTx(ctx, tx, p.NomorSuratID, "pengajuan_cuti", int64(p.ID))
	if err != nil {
		return err
	}
	if linkedID == 0 {
		return nil
	}
	p.NomorSuratID = &linkedID
	if p.Status == "dibatalkan" {
		return cancelNomorSuratSumberTx(ctx, tx, &linkedID, "pengajuan_cuti", int64(p.ID), "Pengajuan cuti dibatalkan", 0)
	}

	var current cutiNomorTersimpan
	if err := tx.QueryRow(ctx, `
		SELECT id, status, nomor_urut, COALESCE(nomor_lengkap, ''),
		       COALESCE(kode_klasifikasi, ''), COALESCE(kode_instansi, '')
		FROM nomor_surat WHERE id = $1 AND deleted_at IS NULL
	`, linkedID).Scan(&current.ID, &current.Status, &current.NomorUrut, &current.NomorLengkap, &current.KodeKlasifikasi, &current.KodeInstansi); err != nil {
		return err
	}

	jenis, err := findJenisSuratTx(ctx, tx, "surat_keluar")
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err := lockNomorSurat(ctx, tx, "surat_keluar", p.TahunSurat); err != nil {
		return err
	}

	raw := strings.TrimSpace(p.NomorSuratKeluar)
	kodeKlas := strings.TrimSpace(p.KodeKlasifikasiSurat)
	if kodeKlas == "" {
		kodeKlas = current.KodeKlasifikasi
	}
	if kodeKlas == "" && jenis != nil {
		kodeKlas = jenis.KodeKlasifikasiDefault
	}
	kodeInst := strings.TrimSpace(p.NamaInstansi)
	if kodeInst == "" {
		kodeInst = current.KodeInstansi
	}

	nomorUrut := current.NomorUrut
	nomorLengkap := current.NomorLengkap
	if raw != "" {
		parsed := parseNomorUrutCuti(raw)
		if jenis != nil {
			if err := validateNomorSuratCutiUnikTx(ctx, tx, jenis.ID, p.TahunSurat, raw, parsed, linkedID); err != nil {
				return err
			}
			nomorUrut = parsed
			if parsed != nil {
				nomorLengkap = formatNomorSuratIntegrasi(jenis, kodeKlas, kodeInst, raw, p.TahunSurat, "")
			} else {
				nomorLengkap = raw
			}
		}
	}

	nama, err := namaPegawaiCutiTx(ctx, tx, p.PegawaiID)
	if err != nil {
		return err
	}
	status := current.Status
	if status == "draft" {
		status = "terbit"
	}
	_, err = tx.Exec(ctx, `
		UPDATE nomor_surat SET
			tahun = $1,
			nomor_urut = $2,
			kode_klasifikasi = $3,
			kode_instansi = $4,
			nomor_lengkap = $5,
			tanggal_surat = $6,
			perihal = $7,
			pengaju_pegawai_id = $8,
			pengaju_nama = $9,
			status = $10,
			updated_at = NOW()
		WHERE id = $11 AND deleted_at IS NULL
	`, p.TahunSurat, nomorUrut, kodeKlas, kodeInst, nomorLengkap,
		p.TanggalSurat, perihalCuti(nama), p.PegawaiID, nama, status, linkedID)
	return err
}

func cancelNomorSuratCutiTx(ctx context.Context, tx pgx.Tx, pengajuanID int, nsID *int64, deletedBy int) error {
	alasan := "Pengajuan cuti dibatalkan"
	if deletedBy > 0 {
		alasan = "Pengajuan cuti dihapus"
	}
	return cancelNomorSuratSumberTx(ctx, tx, nsID, "pengajuan_cuti", int64(pengajuanID), alasan, deletedBy)
}
