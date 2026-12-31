package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSppdDuplikatAktif = errors.New("SPPD aktif untuk pegawai dan SPT tersebut sudah ada")
	ErrSppdJadwalBentrok = errors.New("jadwal SPPD beririsan dengan SPPD aktif pegawai")
	ErrSppdState         = errors.New("status SPPD tidak mengizinkan aksi ini")
	ErrSppdTahunTerkunci = errors.New("tahun surat SPPD terkunci setelah diterbitkan")
)

type SppdFilter struct {
	Tahun        *int
	Bulan        int
	Status       string
	Search       string
	SuratTugasID *int64
	IncludeBatal bool
	Limit        int
	Offset       int
}

type SppdRepository interface {
	Create(ctx context.Context, sppd *entity.Sppd) error
	CreateBatch(ctx context.Context, items []*entity.Sppd) error
	Update(ctx context.Context, sppd *entity.Sppd) error
	FindByID(ctx context.Context, id int64) (*entity.Sppd, error)
	FindAll(ctx context.Context, filter SppdFilter) ([]*entity.Sppd, int, error)
	FindAllForExport(ctx context.Context, filter SppdFilter) ([]*entity.Sppd, error)
	SoftDelete(ctx context.Context, id int64, deletedBy int) error
	Publish(ctx context.Context, id int64, updatedBy int) error
	Finish(ctx context.Context, id int64, updatedBy int) error
	Cancel(ctx context.Context, id int64, alasan string, updatedBy int) error
	HasActiveSppdForSptPegawai(ctx context.Context, suratTugasID int64, pegawaiID int) (bool, error)
	HasActiveCutiOverlap(ctx context.Context, pegawaiID int, mulai, selesai time.Time) (bool, error)
}

type sppdRepository struct {
	db *pgxpool.Pool
}

func NewSppdRepository(db *pgxpool.Pool) SppdRepository {
	return &sppdRepository{db: db}
}

const sppdSelect = `
	SELECT
		s.id, s.nomor_surat_id, s.surat_tugas_id, s.pegawai_id, s.pengaju_pegawai_id,
		s.tahun_surat, COALESCE(s.lembar_ke, ''), s.tanggal_dikeluarkan, COALESCE(s.tempat_dikeluarkan, ''),
		s.pegawai_nama, COALESCE(s.pegawai_label_identitas, 'NIP'), s.pegawai_nomor_identitas,
		s.pegawai_pangkat_golongan, COALESCE(s.pegawai_jabatan, ''), COALESCE(s.pegawai_satuan_kerja, ''),
		COALESCE(s.pengaju_nama, ''), COALESCE(s.pa_label, ''), COALESCE(s.pemberi_perintah, ''),
		COALESCE(s.tingkat_biaya, ''), COALESCE(s.perihal, ''), COALESCE(s.maksud, ''),
		COALESCE(s.alat_angkut, ''), COALESCE(s.tempat_berangkat, ''), COALESCE(s.tempat_tujuan, ''),
		COALESCE(s.lokasi_tujuan_lengkap, ''), s.tanggal_berangkat, s.tanggal_kembali, s.lama_hari, s.pengikut,
		COALESCE(s.pembebanan_skpd, ''), COALESCE(s.kode_sub_kegiatan, ''), COALESCE(s.nama_sub_kegiatan, ''),
		COALESCE(s.kode_rekening, ''), COALESCE(s.keterangan_lain, ''),
		COALESCE(s.penandatangan_label, ''), COALESCE(s.penandatangan_nama, ''),
		s.penandatangan_pangkat, COALESCE(s.penandatangan_nip, ''),
		s.status, COALESCE(s.alasan_batal, ''),
		s.created_by, s.updated_by, s.deleted_by,
		s.created_at, s.updated_at, s.deleted_at,
		COALESCE(n.kode_klasifikasi, ''), COALESCE(n.kode_instansi, ''), n.tanggal_surat,
		n.nomor_urut, COALESCE(n.nomor_lengkap, ''), COALESCE(n.status, 'draft')
	FROM sppd s
	JOIN nomor_surat n ON n.id = s.nomor_surat_id
`

func scanSppd(row pgx.Row) (*entity.Sppd, error) {
	var (
		s           entity.Sppd
		pengikutRaw []byte
	)
	err := row.Scan(
		&s.ID, &s.NomorSuratID, &s.SuratTugasID, &s.PegawaiID, &s.PengajuPegawaiID,
		&s.TahunSurat, &s.LembarKe, &s.TanggalDikeluarkan, &s.TempatDikeluarkan,
		&s.PegawaiNama, &s.PegawaiLabelIdentitas, &s.PegawaiNomorIdentitas,
		&s.PegawaiPangkatGolongan, &s.PegawaiJabatan, &s.PegawaiSatuanKerja,
		&s.PengajuNama, &s.PALabel, &s.PemberiPerintah,
		&s.TingkatBiaya, &s.Perihal, &s.Maksud,
		&s.AlatAngkut, &s.TempatBerangkat, &s.TempatTujuan,
		&s.LokasiTujuanLengkap, &s.TanggalBerangkat, &s.TanggalKembali, &s.LamaHari, &pengikutRaw,
		&s.PembebananSKPD, &s.KodeSubKegiatan, &s.NamaSubKegiatan,
		&s.KodeRekening, &s.KeteranganLain,
		&s.PenandatanganLabel, &s.PenandatanganNama,
		&s.PenandatanganPangkat, &s.PenandatanganNIP,
		&s.Status, &s.AlasanBatal,
		&s.CreatedBy, &s.UpdatedBy, &s.DeletedBy,
		&s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
		&s.KodeKlasifikasi, &s.KodeInstansi, &s.TanggalSurat,
		&s.NomorUrut, &s.NomorLengkap, &s.NomorStatus,
	)
	if err != nil {
		return nil, err
	}
	if len(pengikutRaw) > 0 {
		if err := json.Unmarshal(pengikutRaw, &s.Pengikut); err != nil {
			return nil, fmt.Errorf("gagal membaca pengikut SPPD: %w", err)
		}
	}
	if s.Pengikut == nil {
		s.Pengikut = []entity.SppdPengikut{}
	}
	return &s, nil
}

func sppdStatusNomor(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "batal":
		return "batal"
	case "draft":
		return "draft"
	default:
		return "terbit"
	}
}

func sppdTanggalSurat(s *entity.Sppd) time.Time {
	if !s.TanggalSurat.IsZero() {
		return s.TanggalSurat
	}
	return s.TanggalDikeluarkan
}

func sppdPerihalNomor(s *entity.Sppd) string {
	if v := strings.TrimSpace(s.Perihal); v != "" {
		return v
	}
	return "Perjalanan Dinas"
}

func sppdKodeKlasifikasiTx(ctx context.Context, tx pgx.Tx, jenis *entity.JenisSurat, s *entity.Sppd) (string, error) {
	if v := strings.TrimSpace(s.KodeKlasifikasi); v != "" {
		return v, nil
	}
	if jenis != nil {
		if v := strings.TrimSpace(jenis.KodeKlasifikasiDefault); v != "" {
			return v, nil
		}
	}
	var v string
	err := tx.QueryRow(ctx, `SELECT COALESCE(BTRIM(kode_klasifikasi_surat), '') FROM pengaturan_instansi WHERE id = 1`).Scan(&v)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return strings.TrimSpace(v), nil
}

func sppdKodeInstansiTx(ctx context.Context, tx pgx.Tx, jenis *entity.JenisSurat, s *entity.Sppd) (string, error) {
	if v := resolveKodeInstansiIntegrasi(jenis, s.KodeInstansi); v != "" {
		return v, nil
	}
	var v string
	err := tx.QueryRow(ctx, `SELECT COALESCE(BTRIM(kode_instansi_surat), '') FROM pengaturan_instansi WHERE id = 1`).Scan(&v)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return strings.TrimSpace(v), nil
}

func peekNextNomorExcluding(
	ctx context.Context,
	db queryRower,
	jenisID int64,
	tahun int,
	sisipan string,
	nomorAwal int,
	excludeID int64,
) (int, error) {
	if nomorAwal < 1 {
		nomorAwal = 1
	}
	var maxNomor int
	err := db.QueryRow(ctx, `
		SELECT COALESCE(MAX(nomor_urut), 0)
		FROM nomor_surat
		WHERE jenis_id = $1 AND tahun = $2
		  AND deleted_at IS NULL
		  AND nomor_urut IS NOT NULL
		  AND COALESCE(nomor_sisipan, '') = $3
		  AND ($4 = 0 OR id <> $4)
	`, jenisID, tahun, strings.TrimSpace(sisipan), excludeID).Scan(&maxNomor)
	if err != nil {
		return 0, err
	}
	if maxNomor < nomorAwal {
		return nomorAwal, nil
	}
	return maxNomor + 1, nil
}

func hasActiveSppdDuplicateTx(ctx context.Context, tx pgx.Tx, suratTugasID *int64, pegawaiID int, excludeID int64) (bool, error) {
	if suratTugasID == nil {
		return false, nil
	}
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sppd
			WHERE deleted_at IS NULL
			  AND status <> 'batal'
			  AND surat_tugas_id = $1
			  AND pegawai_id = $2
			  AND ($3 = 0 OR id <> $3)
		)
	`, *suratTugasID, pegawaiID, excludeID).Scan(&exists)
	return exists, err
}

func hasActiveSppdOverlapTx(ctx context.Context, tx pgx.Tx, pegawaiID int, mulai, selesai time.Time, excludeID int64) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sppd
			WHERE deleted_at IS NULL
			  AND status <> 'batal'
			  AND pegawai_id = $1
			  AND tanggal_berangkat <= $3
			  AND tanggal_kembali >= $2
			  AND ($4 = 0 OR id <> $4)
		)
	`, pegawaiID, mulai, selesai, excludeID).Scan(&exists)
	return exists, err
}

func lockNomorSuratYears(ctx context.Context, tx pgx.Tx, kode string, years ...int) error {
	uniq := make([]int, 0, len(years))
	seen := map[int]bool{}
	for _, y := range years {
		if !seen[y] {
			seen[y] = true
			uniq = append(uniq, y)
		}
	}
	sort.Ints(uniq)
	for _, y := range uniq {
		if err := lockNomorSurat(ctx, tx, kode, y); err != nil {
			return err
		}
	}
	return nil
}

func marshalSppdPengikut(items []entity.SppdPengikut) ([]byte, error) {
	if items == nil {
		items = []entity.SppdPengikut{}
	}
	return json.Marshal(items)
}

func createSppdTx(ctx context.Context, tx pgx.Tx, s *entity.Sppd) error {
	s.Status = strings.TrimSpace(s.Status)
	if s.Status == "" {
		s.Status = "draft"
	}
	dup, err := hasActiveSppdDuplicateTx(ctx, tx, s.SuratTugasID, s.PegawaiID, 0)
	if err != nil {
		return err
	}
	if dup {
		return ErrSppdDuplikatAktif
	}
	overlap, err := hasActiveSppdOverlapTx(ctx, tx, s.PegawaiID, s.TanggalBerangkat, s.TanggalKembali, 0)
	if err != nil {
		return err
	}
	if overlap {
		return ErrSppdJadwalBentrok
	}

	jenis, err := findJenisSuratTx(ctx, tx, "sppd")
	if err != nil {
		return err
	}
	if err := lockNomorSurat(ctx, tx, jenis.Kode, s.TahunSurat); err != nil {
		return err
	}
	nomorAwal := effectiveNomorAwal(jenis, 0)
	urut, err := peekNextNomorExcluding(ctx, tx, jenis.ID, s.TahunSurat, "", nomorAwal, 0)
	if err != nil {
		return err
	}
	kodeKlasifikasi, err := sppdKodeKlasifikasiTx(ctx, tx, jenis, s)
	if err != nil {
		return err
	}
	kodeInstansi, err := sppdKodeInstansiTx(ctx, tx, jenis, s)
	if err != nil {
		return err
	}
	tanggalSurat := sppdTanggalSurat(s)
	nomorLengkap := formatNomorSuratIntegrasi(jenis, kodeKlasifikasi, kodeInstansi, strconv.Itoa(urut), s.TahunSurat, "")
	statusNomor := sppdStatusNomor(s.Status)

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
			'sppd', NULL, $11, '',
			$12, $12
		)
		RETURNING id
	`, jenis.ID, s.TahunSurat, urut,
		kodeKlasifikasi, kodeInstansi, nomorLengkap, tanggalSurat,
		sppdPerihalNomor(s), s.PengajuPegawaiID, s.PengajuNama, statusNomor,
		s.CreatedBy).Scan(&nsID)
	if err != nil {
		return err
	}

	pengikutRaw, err := marshalSppdPengikut(s.Pengikut)
	if err != nil {
		return err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO sppd (
			nomor_surat_id, surat_tugas_id, pegawai_id, pengaju_pegawai_id,
			tahun_surat, lembar_ke, tanggal_dikeluarkan, tempat_dikeluarkan,
			pegawai_nama, pegawai_label_identitas, pegawai_nomor_identitas,
			pegawai_pangkat_golongan, pegawai_jabatan, pegawai_satuan_kerja,
			pengaju_nama, pa_label, pemberi_perintah,
			tingkat_biaya, perihal, maksud, alat_angkut,
			tempat_berangkat, tempat_tujuan, lokasi_tujuan_lengkap,
			tanggal_berangkat, tanggal_kembali, lama_hari, pengikut,
			pembebanan_skpd, kode_sub_kegiatan, nama_sub_kegiatan, kode_rekening, keterangan_lain,
			penandatangan_label, penandatangan_nama, penandatangan_pangkat, penandatangan_nip,
			status, alasan_batal, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11,
			$12, $13, $14,
			$15, $16, $17,
			$18, $19, $20, $21,
			$22, $23, $24,
			$25, $26, $27, $28::jsonb,
			$29, $30, $31, $32, $33,
			$34, $35, $36, $37,
			$38, $39, $40, $40
		)
		RETURNING id, created_at, updated_at
	`, nsID, s.SuratTugasID, s.PegawaiID, s.PengajuPegawaiID,
		s.TahunSurat, s.LembarKe, s.TanggalDikeluarkan, s.TempatDikeluarkan,
		s.PegawaiNama, s.PegawaiLabelIdentitas, s.PegawaiNomorIdentitas,
		s.PegawaiPangkatGolongan, s.PegawaiJabatan, s.PegawaiSatuanKerja,
		s.PengajuNama, s.PALabel, s.PemberiPerintah,
		s.TingkatBiaya, s.Perihal, s.Maksud, s.AlatAngkut,
		s.TempatBerangkat, s.TempatTujuan, s.LokasiTujuanLengkap,
		s.TanggalBerangkat, s.TanggalKembali, s.LamaHari, string(pengikutRaw),
		s.PembebananSKPD, s.KodeSubKegiatan, s.NamaSubKegiatan, s.KodeRekening, s.KeteranganLain,
		s.PenandatanganLabel, s.PenandatanganNama, s.PenandatanganPangkat, s.PenandatanganNIP,
		s.Status, s.AlasanBatal, s.CreatedBy,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE nomor_surat SET source_id = $1 WHERE id = $2`, s.ID, nsID); err != nil {
		return err
	}
	urutCopy := urut
	s.NomorSuratID = nsID
	s.NomorUrut = &urutCopy
	s.NomorLengkap = nomorLengkap
	s.KodeKlasifikasi = kodeKlasifikasi
	s.KodeInstansi = kodeInstansi
	s.TanggalSurat = tanggalSurat
	s.NomorStatus = statusNomor
	if s.UpdatedBy == nil {
		s.UpdatedBy = s.CreatedBy
	}
	return nil
}

func (r *sppdRepository) Create(ctx context.Context, sppd *entity.Sppd) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := createSppdTx(ctx, tx, sppd); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *sppdRepository) CreateBatch(ctx context.Context, items []*entity.Sppd) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, item := range items {
		if err := createSppdTx(ctx, tx, item); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *sppdRepository) Update(ctx context.Context, sppd *entity.Sppd) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		existingStatus    string
		existingNomorID   int64
		existingNomorStat string
		existingNomorThn  int
		existingNomorUrut *int
		existingKodeKlas  string
		existingKodeInst  string
	)
	err = tx.QueryRow(ctx, `
		SELECT s.status, n.id, n.status, n.tahun, n.nomor_urut,
		       COALESCE(n.kode_klasifikasi, ''), COALESCE(n.kode_instansi, '')
		FROM sppd s
		JOIN nomor_surat n ON n.id = s.nomor_surat_id
		WHERE s.id = $1 AND s.deleted_at IS NULL
		FOR UPDATE OF s, n
	`, sppd.ID).Scan(&existingStatus, &existingNomorID, &existingNomorStat,
		&existingNomorThn, &existingNomorUrut, &existingKodeKlas, &existingKodeInst)
	if err != nil {
		return err
	}
	if existingStatus == "batal" || existingNomorStat == "batal" {
		return ErrSppdState
	}

	dup, err := hasActiveSppdDuplicateTx(ctx, tx, sppd.SuratTugasID, sppd.PegawaiID, sppd.ID)
	if err != nil {
		return err
	}
	if dup {
		return ErrSppdDuplikatAktif
	}
	overlap, err := hasActiveSppdOverlapTx(ctx, tx, sppd.PegawaiID, sppd.TanggalBerangkat, sppd.TanggalKembali, sppd.ID)
	if err != nil {
		return err
	}
	if overlap {
		return ErrSppdJadwalBentrok
	}

	jenis, err := findJenisSuratTx(ctx, tx, "sppd")
	if err != nil {
		return err
	}
	issued := existingStatus == "terbit" || existingStatus == "selesai" || existingNomorStat == "terbit"
	if issued && sppd.TahunSurat != existingNomorThn {
		return ErrSppdTahunTerkunci
	}
	if err := lockNomorSuratYears(ctx, tx, jenis.Kode, existingNomorThn, sppd.TahunSurat); err != nil {
		return err
	}

	nomorUrut := existingNomorUrut
	if !issued && (nomorUrut == nil || sppd.TahunSurat != existingNomorThn) {
		nomorAwal := effectiveNomorAwal(jenis, 0)
		urut, err := peekNextNomorExcluding(ctx, tx, jenis.ID, sppd.TahunSurat, "", nomorAwal, existingNomorID)
		if err != nil {
			return err
		}
		nomorUrut = &urut
	}
	if nomorUrut == nil {
		return ErrSppdState
	}

	if strings.TrimSpace(sppd.KodeKlasifikasi) == "" {
		sppd.KodeKlasifikasi = existingKodeKlas
	}
	if strings.TrimSpace(sppd.KodeInstansi) == "" {
		sppd.KodeInstansi = existingKodeInst
	}
	kodeKlasifikasi, err := sppdKodeKlasifikasiTx(ctx, tx, jenis, sppd)
	if err != nil {
		return err
	}
	kodeInstansi, err := sppdKodeInstansiTx(ctx, tx, jenis, sppd)
	if err != nil {
		return err
	}
	tanggalSurat := sppdTanggalSurat(sppd)
	nomorLengkap := formatNomorSuratIntegrasi(jenis, kodeKlasifikasi, kodeInstansi, strconv.Itoa(*nomorUrut), sppd.TahunSurat, "")
	statusNomor := "draft"
	if issued || existingNomorStat == "terbit" {
		statusNomor = "terbit"
	}
	sppd.Status = existingStatus
	sppd.Status = strings.TrimSpace(sppd.Status)
	if sppd.Status == "" {
		sppd.Status = "draft"
	}

	if _, err := tx.Exec(ctx, `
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
			updated_by = $11,
			updated_at = NOW()
		WHERE id = $12
	`, sppd.TahunSurat, *nomorUrut, kodeKlasifikasi, kodeInstansi, nomorLengkap,
		tanggalSurat, sppdPerihalNomor(sppd), sppd.PengajuPegawaiID, sppd.PengajuNama,
		statusNomor, sppd.UpdatedBy, existingNomorID); err != nil {
		return err
	}

	pengikutRaw, err := marshalSppdPengikut(sppd.Pengikut)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE sppd SET
			surat_tugas_id = $1,
			pegawai_id = $2,
			pengaju_pegawai_id = $3,
			tahun_surat = $4,
			lembar_ke = $5,
			tanggal_dikeluarkan = $6,
			tempat_dikeluarkan = $7,
			pegawai_nama = $8,
			pegawai_label_identitas = $9,
			pegawai_nomor_identitas = $10,
			pegawai_pangkat_golongan = $11,
			pegawai_jabatan = $12,
			pegawai_satuan_kerja = $13,
			pengaju_nama = $14,
			pa_label = $15,
			pemberi_perintah = $16,
			tingkat_biaya = $17,
			perihal = $18,
			maksud = $19,
			alat_angkut = $20,
			tempat_berangkat = $21,
			tempat_tujuan = $22,
			lokasi_tujuan_lengkap = $23,
			tanggal_berangkat = $24,
			tanggal_kembali = $25,
			lama_hari = $26,
			pengikut = $27::jsonb,
			pembebanan_skpd = $28,
			kode_sub_kegiatan = $29,
			nama_sub_kegiatan = $30,
			kode_rekening = $31,
			keterangan_lain = $32,
			penandatangan_label = $33,
			penandatangan_nama = $34,
			penandatangan_pangkat = $35,
			penandatangan_nip = $36,
			status = $37,
			updated_by = $38,
			updated_at = NOW()
		WHERE id = $39 AND deleted_at IS NULL
	`, sppd.SuratTugasID, sppd.PegawaiID, sppd.PengajuPegawaiID, sppd.TahunSurat,
		sppd.LembarKe, sppd.TanggalDikeluarkan, sppd.TempatDikeluarkan,
		sppd.PegawaiNama, sppd.PegawaiLabelIdentitas, sppd.PegawaiNomorIdentitas,
		sppd.PegawaiPangkatGolongan, sppd.PegawaiJabatan, sppd.PegawaiSatuanKerja,
		sppd.PengajuNama, sppd.PALabel, sppd.PemberiPerintah,
		sppd.TingkatBiaya, sppd.Perihal, sppd.Maksud, sppd.AlatAngkut,
		sppd.TempatBerangkat, sppd.TempatTujuan, sppd.LokasiTujuanLengkap,
		sppd.TanggalBerangkat, sppd.TanggalKembali, sppd.LamaHari, string(pengikutRaw),
		sppd.PembebananSKPD, sppd.KodeSubKegiatan, sppd.NamaSubKegiatan, sppd.KodeRekening, sppd.KeteranganLain,
		sppd.PenandatanganLabel, sppd.PenandatanganNama, sppd.PenandatanganPangkat, sppd.PenandatanganNIP,
		sppd.Status, sppd.UpdatedBy, sppd.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	sppd.NomorSuratID = existingNomorID
	sppd.NomorUrut = nomorUrut
	sppd.NomorLengkap = nomorLengkap
	sppd.KodeKlasifikasi = kodeKlasifikasi
	sppd.KodeInstansi = kodeInstansi
	sppd.TanggalSurat = tanggalSurat
	sppd.NomorStatus = statusNomor
	return tx.Commit(ctx)
}

func (r *sppdRepository) FindByID(ctx context.Context, id int64) (*entity.Sppd, error) {
	return scanSppd(r.db.QueryRow(ctx, sppdSelect+` WHERE s.id = $1 AND s.deleted_at IS NULL`, id))
}

func buildSppdWhere(filter SppdFilter, forExport bool) (string, []any) {
	where := []string{"s.deleted_at IS NULL"}
	args := make([]any, 0, 8)
	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if filter.Tahun != nil {
		add("s.tahun_surat = $%d", *filter.Tahun)
	}
	if filter.Bulan > 0 {
		add("EXTRACT(MONTH FROM s.tanggal_dikeluarkan)::int = $%d", filter.Bulan)
	}
	if st := strings.TrimSpace(filter.Status); st != "" {
		add("s.status = $%d", st)
	}
	if filter.SuratTugasID != nil {
		add("s.surat_tugas_id = $%d", *filter.SuratTugasID)
	}
	if forExport && !filter.IncludeBatal {
		where = append(where, "s.status <> 'batal'")
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		args = append(args, "%"+escapeLike(q)+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf(`(
			COALESCE(n.nomor_lengkap, '') ILIKE $%d ESCAPE '\'
			OR COALESCE(s.perihal, '') ILIKE $%d ESCAPE '\'
			OR COALESCE(s.maksud, '') ILIKE $%d ESCAPE '\'
			OR COALESCE(s.pegawai_nama, '') ILIKE $%d ESCAPE '\'
			OR COALESCE(s.pengaju_nama, '') ILIKE $%d ESCAPE '\'
			OR COALESCE(s.tempat_tujuan, '') ILIKE $%d ESCAPE '\'
			OR COALESCE(s.kode_rekening, '') ILIKE $%d ESCAPE '\'
			OR COALESCE(s.kode_sub_kegiatan, '') ILIKE $%d ESCAPE '\'
		)`, idx, idx, idx, idx, idx, idx, idx, idx))
	}
	return strings.Join(where, " AND "), args
}

func (r *sppdRepository) FindAll(ctx context.Context, filter SppdFilter) ([]*entity.Sppd, int, error) {
	where, args := buildSppdWhere(filter, false)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM sppd s JOIN nomor_surat n ON n.id = s.nomor_surat_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)
	query := sppdSelect + ` WHERE ` + where +
		fmt.Sprintf(` ORDER BY s.tanggal_dikeluarkan DESC, s.id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]*entity.Sppd, 0)
	for rows.Next() {
		item, err := scanSppd(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, item)
	}
	return list, total, rows.Err()
}

func (r *sppdRepository) FindAllForExport(ctx context.Context, filter SppdFilter) ([]*entity.Sppd, error) {
	where, args := buildSppdWhere(filter, true)
	query := sppdSelect + ` WHERE ` + where + ` ORDER BY s.tanggal_dikeluarkan ASC, s.id ASC`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.Sppd, 0)
	for rows.Next() {
		item, err := scanSppd(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *sppdRepository) SoftDelete(ctx context.Context, id int64, deletedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var (
		status string
		nsID   int64
	)
	err = tx.QueryRow(ctx, `
		SELECT status, nomor_surat_id FROM sppd
		WHERE id = $1 AND deleted_at IS NULL
		FOR UPDATE
	`, id).Scan(&status, &nsID)
	if err != nil {
		return err
	}
	if status != "draft" {
		return ErrSppdState
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sppd SET deleted_at = NOW(), deleted_by = NULLIF($2,0),
			updated_by = NULLIF($2,0), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, deletedBy); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET status = 'batal',
			alasan_batal = CASE WHEN BTRIM(alasan_batal) = '' THEN 'SPPD draft dihapus' ELSE alasan_batal END,
			updated_by = COALESCE(NULLIF($2,0), updated_by), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL AND status <> 'batal'
	`, nsID, deletedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *sppdRepository) Publish(ctx context.Context, id int64, updatedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var (
		status      string
		nsID        int64
		nsStatus    string
		nsTahun     int
		nsNomorUrut *int
		nsKodeKlas  string
		nsKodeInst  string
		nsPerihal   string
	)
	err = tx.QueryRow(ctx, `
		SELECT s.status, n.id, n.status, n.tahun, n.nomor_urut,
		       COALESCE(n.kode_klasifikasi, ''), COALESCE(n.kode_instansi, ''),
		       COALESCE(n.perihal, '')
		FROM sppd s JOIN nomor_surat n ON n.id = s.nomor_surat_id
		WHERE s.id = $1 AND s.deleted_at IS NULL
		FOR UPDATE OF s, n
	`, id).Scan(&status, &nsID, &nsStatus, &nsTahun, &nsNomorUrut, &nsKodeKlas, &nsKodeInst, &nsPerihal)
	if err != nil {
		return err
	}
	if status != "draft" || nsStatus == "batal" {
		return ErrSppdState
	}
	nomorLengkap := ""
	if nsNomorUrut == nil {
		jenis, err := findJenisSuratTx(ctx, tx, "sppd")
		if err != nil {
			return err
		}
		if err := lockNomorSurat(ctx, tx, jenis.Kode, nsTahun); err != nil {
			return err
		}
		urut, err := peekNextNomorExcluding(ctx, tx, jenis.ID, nsTahun, "", effectiveNomorAwal(jenis, 0), nsID)
		if err != nil {
			return err
		}
		nsNomorUrut = &urut
		nomorLengkap = formatNomorSuratIntegrasi(jenis, nsKodeKlas, nsKodeInst, strconv.Itoa(urut), nsTahun, "")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sppd SET status = 'terbit', updated_by = NULLIF($2,0), updated_at = NOW()
		WHERE id = $1 AND status = 'draft' AND deleted_at IS NULL
	`, id, updatedBy); err != nil {
		return err
	}
	if nomorLengkap != "" {
		if _, err := tx.Exec(ctx, `
			UPDATE nomor_surat SET status = 'terbit', nomor_urut = $1, nomor_lengkap = $2,
				updated_by = NULLIF($3,0), updated_at = NOW()
			WHERE id = $4 AND deleted_at IS NULL AND status <> 'batal'
		`, *nsNomorUrut, nomorLengkap, updatedBy, nsID); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE nomor_surat SET status = 'terbit',
				updated_by = NULLIF($2,0), updated_at = NOW()
			WHERE id = $1 AND deleted_at IS NULL AND status <> 'batal'
		`, nsID, updatedBy); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *sppdRepository) Finish(ctx context.Context, id int64, updatedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM sppd WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&status); err != nil {
		return err
	}
	if status != "terbit" {
		return ErrSppdState
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sppd SET status = 'selesai', updated_by = NULLIF($2,0), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, updatedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *sppdRepository) Cancel(ctx context.Context, id int64, alasan string, updatedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var (
		status string
		nsID   int64
	)
	err = tx.QueryRow(ctx, `
		SELECT status, nomor_surat_id FROM sppd
		WHERE id = $1 AND deleted_at IS NULL
		FOR UPDATE
	`, id).Scan(&status, &nsID)
	if err != nil {
		return err
	}
	if status == "batal" {
		return ErrSppdState
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sppd SET status = 'batal', alasan_batal = $1,
			updated_by = NULLIF($2,0), updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`, alasan, updatedBy, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET status = 'batal',
			alasan_batal = CASE WHEN BTRIM(alasan_batal) = '' THEN $1 ELSE alasan_batal END,
			updated_by = COALESCE(NULLIF($2,0), updated_by), updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`, alasan, updatedBy, nsID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *sppdRepository) HasActiveSppdForSptPegawai(ctx context.Context, suratTugasID int64, pegawaiID int) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sppd
			WHERE deleted_at IS NULL AND status <> 'batal'
			  AND surat_tugas_id = $1 AND pegawai_id = $2
		)
	`, suratTugasID, pegawaiID).Scan(&exists)
	return exists, err
}

func (r *sppdRepository) HasActiveCutiOverlap(ctx context.Context, pegawaiID int, mulai, selesai time.Time) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pengajuan_cuti
			WHERE deleted_at IS NULL AND status = 'aktif'
			  AND pegawai_id = $1
			  AND tanggal_mulai <= $3
			  AND tanggal_selesai >= $2
		)
	`, pegawaiID, mulai, selesai).Scan(&exists)
	return exists, err
}
