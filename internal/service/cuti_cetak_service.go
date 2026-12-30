package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/cuti"

	"github.com/nguyenthenguyen/docx"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type CutiCetakService interface {
	CetakSurat(ctx context.Context, id int) (*bytes.Buffer, string, error)
	CetakFormulir(ctx context.Context, id int) (*bytes.Buffer, string, error)
	CetakSuratPDF(ctx context.Context, id int) (*bytes.Buffer, string, error)
	CetakFormulirPDF(ctx context.Context, id int) (*bytes.Buffer, string, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type cutiCetakService struct {
	pengajuanRepo repository.PengajuanCutiRepository
	pegawaiRepo   repository.PegawaiRepository
	jenisCutiRepo repository.JenisCutiRepository
	kuotaRepo     repository.KuotaCutiRepository
	templateDir   string
	converter     converter.Converter
	instansi      config.InstansiConfig
}

type CutiCetakOption func(*cutiCetakService)

func WithConverter(c converter.Converter) CutiCetakOption {
	return func(s *cutiCetakService) { s.converter = c }
}

func WithInstansi(i config.InstansiConfig) CutiCetakOption {
	return func(s *cutiCetakService) { s.instansi = i }
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewCutiCetakService(
	pengajuanRepo repository.PengajuanCutiRepository,
	pegawaiRepo repository.PegawaiRepository,
	jenisCutiRepo repository.JenisCutiRepository,
	kuotaRepo repository.KuotaCutiRepository,
	templateDir string,
	opts ...CutiCetakOption,
) CutiCetakService {
	s := &cutiCetakService{
		pengajuanRepo: pengajuanRepo,
		pegawaiRepo:   pegawaiRepo,
		jenisCutiRepo: jenisCutiRepo,
		kuotaRepo:     kuotaRepo,
		templateDir:   templateDir,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ==========================================
// 4. CETAK SURAT IZIN CUTI
// ==========================================
func (s *cutiCetakService) CetakSurat(ctx context.Context, id int) (*bytes.Buffer, string, error) {
	// --- 1. Fetch data lengkap ---
	data, err := s.fetchData(ctx, id)
	if err != nil {
		return nil, "", err
	}

	// --- 2. Load template ---
	templatePath := filepath.Join(s.templateDir, "surat_izin_cuti.docx")
	doc, err := docx.ReadDocxFile(templatePath)
	if err != nil {
		return nil, "", fmt.Errorf("gagal load template: %w", err)
	}
	defer doc.Close()

	// --- 3. Susun replacements ---
	instansi := s.instansi

	replacements := map[string]string{
		"{{jenis_cuti_upper}}": strings.ToUpper(data.JenisCuti.Nama),
		"{{nomor_surat}}": s.formatNomorSurat(
			data.Pengajuan.NomorUrutSurat,
			data.Pengajuan.TanggalSurat.Year(),
			instansi,
		),
		"{{tahun}}":             strconv.Itoa(data.Pengajuan.TanggalMulai.Year()),
		"{{nama_lengkap}}":      data.NamaLengkap,
		"{{nip}}":               data.Pegawai.NIP,
		"{{golongan}}":          data.Golongan,
		"{{jabatan}}":           data.Jabatan,
		"{{satuan_organisasi}}": data.SatuanKerja,
		"{{masa_kerja}}":        data.MasaKerja,
		"{{jumlah_hari}}":       strconv.Itoa(data.Pengajuan.JumlahHariKerja),
		"{{jumlah_huruf}}":      cuti.AngkaKeHuruf(data.Pengajuan.JumlahHariKerja),
		"{{tanggal_mulai}}":     cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai),
		"{{tanggal_selesai}}":   cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai),
		"{{alamat}}":            data.Pengajuan.AlamatSelamaCuti,
		"{{telepon}}":           data.Pengajuan.TeleponSelamaCuti,
		"{{kota}}":              instansi.Kota,
		"{{tanggal_surat}}":     cuti.FormatTanggalIndo(data.Pengajuan.TanggalSurat),
		"{{nama_kadis}}":        data.NamaKadis,
		"{{pangkat_kadis}}":     data.PangkatKadis,
		"{{nip_kadis}}":         data.NIPKadis,
	}

	// --- 4. Replace placeholder ---
	editable := doc.Editable()
	for key, value := range replacements {
		editable.Replace(key, value, -1)
	}

	// --- 5. Write ke buffer ---
	var buf bytes.Buffer
	if err := editable.Write(&buf); err != nil {
		return nil, "", fmt.Errorf("gagal write DOCX: %w", err)
	}

	// --- 6. Nama file: jenis pengajuan + nama panggilan/full name ---
	filename := fmt.Sprintf("surat_izin_cuti_%s.docx", s.namaFilePegawai(data.Pegawai))

	return &buf, filename, nil
}

// ==========================================
// 5. CETAK FORMULIR PERMINTAAN CUTI
// ==========================================
func (s *cutiCetakService) CetakFormulir(ctx context.Context, id int) (*bytes.Buffer, string, error) {
	// --- 1. Fetch data lengkap ---
	data, err := s.fetchData(ctx, id)
	if err != nil {
		return nil, "", err
	}

	// --- 2. Load template ---
	templatePath := filepath.Join(s.templateDir, "formulir_permintaan_cuti.docx")
	doc, err := docx.ReadDocxFile(templatePath)
	if err != nil {
		return nil, "", fmt.Errorf("gagal load template: %w", err)
	}
	defer doc.Close()

	// --- 3. Siapkan checkbox ---
	checkboxMap := s.buildCheckboxMap(data.JenisCuti.Kode)

	// --- 4. Ambil snapshot kuota dari entity PengajuanCuti ---
	//        Snapshot sudah dihitung saat Create (pengajuan_cuti_service.go)
	//        Jadi di sini tinggal pakai — tidak perlu hitung ulang.
	sisaN2 := data.Pengajuan.SisaN2
	sisaN1 := data.Pengajuan.SisaN1
	sisaN := data.Pengajuan.SisaN
	carryN2 := data.Pengajuan.CarryN2
	carryN1 := data.Pengajuan.CarryN1
	sisaNRumus := data.Pengajuan.SisaNRumus

	// --- 5. Susun replacements ---
	instansi := s.instansi

	replacements := map[string]string{
		"{{kota}}":                instansi.Kota,
		"{{tanggal_surat}}":       cuti.FormatTanggalIndo(data.Pengajuan.TanggalSurat),
		"{{nama_lengkap}}":        data.NamaLengkap,
		"{{nip}}":                 data.Pegawai.NIP,
		"{{jabatan}}":             data.Jabatan,
		"{{golongan}}":            data.Golongan,
		"{{satuan_organisasi}}":   data.SatuanKerja,
		"{{masa_kerja}}":          data.MasaKerja,
		"{{checkbox_tahunan}}":    checkboxMap["TAHUNAN"],
		"{{checkbox_besar}}":      checkboxMap["BESAR"],
		"{{checkbox_sakit}}":      checkboxMap["SAKIT"],
		"{{checkbox_melahirkan}}": checkboxMap["MELAHIRKAN"],
		"{{checkbox_alasan}}":     checkboxMap["ALASAN_PENTING"],
		"{{checkbox_luar}}":       checkboxMap["LUAR_TANGGUNGAN"],
		"{{alasan}}":              data.Pengajuan.Alasan,
		"{{jumlah_hari}}":         strconv.Itoa(data.Pengajuan.JumlahHariKerja),
		"{{jumlah_huruf}}":        cuti.AngkaKeHuruf(data.Pengajuan.JumlahHariKerja),
		"{{tanggal_mulai}}":       cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai),
		"{{tanggal_selesai}}":     cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai),

		// Sisa murni (angka)
		"{{sisa_n2}}": strconv.Itoa(sisaN2),
		"{{sisa_n1}}": strconv.Itoa(sisaN1),
		"{{sisa_n}}":  strconv.Itoa(sisaN),

		// Carry ke N
		"{{carry_n2}}": strconv.Itoa(carryN2),
		"{{carry_n1}}": strconv.Itoa(carryN1),

		// Rumus total tersedia di N
		"{{sisa_n_rumus}}": sisaNRumus,

		"{{alamat}}":           data.Pengajuan.AlamatSelamaCuti,
		"{{telepon}}":          data.Pengajuan.TeleponSelamaCuti,
		"{{jabatan_atasan_1}}": data.JabatanAtasan1,
		"{{nama_atasan_1}}":    data.NamaAtasan1,
		"{{nip_atasan_1}}":     data.NIPAtasan1,
		"{{jabatan_atasan_2}}": data.JabatanAtasan2,
		"{{nama_atasan_2}}":    data.NamaAtasan2,
		"{{nip_atasan_2}}":     data.NIPAtasan2,
		"{{nama_kadis}}":       data.NamaKadis,
		"{{nip_kadis}}":        data.NIPKadis,
	}

	// --- 6. Replace placeholder ---
	editable := doc.Editable()
	for key, value := range replacements {
		editable.Replace(key, value, -1)
	}

	// --- 7. Write ke buffer ---
	var buf bytes.Buffer
	if err := editable.Write(&buf); err != nil {
		return nil, "", fmt.Errorf("gagal write DOCX: %w", err)
	}

	// --- 8. Nama file: jenis pengajuan + nama panggilan/full name ---
	filename := fmt.Sprintf("formulir_permintaan_cuti_%s.docx", s.namaFilePegawai(data.Pegawai))

	return &buf, filename, nil
}

// ==========================================
// 5b. CETAK PDF — DOCX dirender lalu dikonversi
// ==========================================
func (s *cutiCetakService) CetakSuratPDF(ctx context.Context, id int) (*bytes.Buffer, string, error) {
	buf, filename, err := s.CetakSurat(ctx, id)
	if err != nil {
		return nil, "", err
	}
	return s.convertToPDF(ctx, buf, filename)
}

func (s *cutiCetakService) CetakFormulirPDF(ctx context.Context, id int) (*bytes.Buffer, string, error) {
	buf, filename, err := s.CetakFormulir(ctx, id)
	if err != nil {
		return nil, "", err
	}
	return s.convertToPDF(ctx, buf, filename)
}

func (s *cutiCetakService) convertToPDF(ctx context.Context, docxBuf *bytes.Buffer, filename string) (*bytes.Buffer, string, error) {
	if s.converter == nil {
		return nil, "", apperror.ErrServiceUnavailable
	}
	pdf, err := s.converter.ConvertDOCXToPDF(ctx, filename, docxBuf.Bytes())
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", apperror.ErrServiceUnavailable, err)
	}
	pdfName := strings.TrimSuffix(filename, filepath.Ext(filename)) + ".pdf"
	return bytes.NewBuffer(pdf), pdfName, nil
}

// ==========================================
// 6. HELPER: FETCH DATA LENGKAP
// ==========================================
type cetakData struct {
	Pengajuan *entity.PengajuanCuti
	Pegawai   *entity.Pegawai
	JenisCuti *entity.JenisCuti
	Kuota     *entity.KuotaCuti

	PegawaiLengkap *entity.PegawaiLengkap

	NamaLengkap string
	Jabatan     string
	Golongan    string
	SatuanKerja string
	MasaKerja   string

	JabatanAtasan1 string
	NamaAtasan1    string
	NIPAtasan1     string
	JabatanAtasan2 string
	NamaAtasan2    string
	NIPAtasan2     string

	NamaKadis    string
	PangkatKadis string
	NIPKadis     string
}

func (s *cutiCetakService) fetchData(ctx context.Context, id int) (*cetakData, error) {
	pengajuan, err := s.pengajuanRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("pengajuan tidak ditemukan: %w (%v)", apperror.ErrNotFound, err)
	}

	pegawai, err := s.pegawaiRepo.FindByID(ctx, pengajuan.PegawaiID)
	if err != nil {
		return nil, fmt.Errorf("pegawai tidak ditemukan: %w (%v)", apperror.ErrNotFound, err)
	}

	jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, pengajuan.JenisCutiID)
	if err != nil {
		return nil, fmt.Errorf("jenis cuti tidak ditemukan: %w (%v)", apperror.ErrNotFound, err)
	}

	// Ambil kuota tahun berjalan (masih dipakai untuk keperluan lain kalau perlu)
	tahun := pengajuan.TanggalMulai.Year()
	kuota, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, pengajuan.PegawaiID, pengajuan.JenisCutiID, tahun)

	data := &cetakData{
		Pengajuan: pengajuan,
		Pegawai:   pegawai,
		JenisCuti: jenisCuti,
		Kuota:     kuota,
	}

	data.NamaLengkap = s.formatNamaLengkap(pegawai)

	pegawaiLengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, pegawai.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal fetch pegawai lengkap: %w", err)
	}
	data.PegawaiLengkap = pegawaiLengkap

	data.Jabatan = pegawaiLengkap.JabatanNama
	if data.Jabatan == "" {
		data.Jabatan = "-"
	}

	data.Golongan = pegawaiLengkap.GolonganKodeRuang
	if data.Golongan == "" {
		data.Golongan = "-"
	}

	data.SatuanKerja = pegawaiLengkap.SatuanKerjaNama
	if data.SatuanKerja == "" {
		data.SatuanKerja = "-"
	}

	// Masa kerja: NIP (PNS) → fallback TMT Jabatan (PPPK)
	if mk, err := cuti.HitungMasaKerjaDariNIP(pegawai.NIP, pengajuan.TanggalSurat); err == nil {
		data.MasaKerja = mk.Format()
	} else if pegawaiLengkap.TMTJabatan != "" {
		if tmtJabatan, err := time.Parse("2006-01-02", pegawaiLengkap.TMTJabatan); err == nil {
			mk := cuti.HitungMasaKerjaDariTMT(tmtJabatan, pengajuan.TanggalSurat)
			data.MasaKerja = mk.Format()
		} else {
			data.MasaKerja = "-"
		}
	} else {
		data.MasaKerja = "-"
	}

	if err := s.fetchPejabat(ctx, data, pegawaiLengkap); err != nil {
		slog.Warn("gagal mengambil data pejabat untuk cetak cuti", "pengajuan_id", id, "error", err)
	}

	return data, nil
}

// ==========================================
// 6b. HELPER: FETCH PEJABAT
// ==========================================
func (s *cutiCetakService) fetchPejabat(
	ctx context.Context,
	data *cetakData,
	pegawaiLengkap *entity.PegawaiLengkap,
) error {
	if pegawaiLengkap == nil {
		return errors.New("data pegawai lengkap tidak tersedia")
	}

	selfID, parentID, rootID, err := s.pegawaiRepo.FindSatkerHierarchy(
		ctx,
		int64(pegawaiLengkap.SatuanKerjaID),
	)
	if err != nil {
		return fmt.Errorf("gagal fetch hierarki satker: %w", err)
	}
	_ = parentID
	_ = rootID

	// ==========================================
	// ✅ GUARD: Skip kalau satkerID = 0 (data satker tidak valid)
	// ==========================================
	// Kalau satkerID = 0, berarti pegawai tidak punya satker / data rusak.
	// Tidak perlu cari pejabat — langsung set "-" supaya template tetap render.
	if selfID <= 0 {
		data.JabatanAtasan1 = "-"
		data.NamaAtasan1 = "-"
		data.NIPAtasan1 = "-"
		data.JabatanAtasan2 = "-"
		data.NamaAtasan2 = "-"
		data.NIPAtasan2 = "-"
		data.NamaKadis = "-"
		data.PangkatKadis = "-"
		data.NIPKadis = "-"
		return nil
	}

	atasan1, err := s.pegawaiRepo.FindPejabatByEselon(ctx, selfID, 3, data.Pegawai.ID)
	if err == nil && atasan1 != nil {
		data.NamaAtasan1 = strings.ToUpper(atasan1.Nama)
		data.NIPAtasan1 = atasan1.NIP

		atasan1Lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, atasan1.ID)
		if err == nil && atasan1Lengkap != nil {
			data.JabatanAtasan1 = strings.ToUpper(atasan1Lengkap.JabatanNama)
		}
	}

	if parentID > 0 {
		atasan2, err := s.pegawaiRepo.FindPejabatByEselon(ctx, parentID, 2, 0)
		if err == nil && atasan2 != nil {
			data.NamaAtasan2 = strings.ToUpper(atasan2.Nama)
			data.NIPAtasan2 = atasan2.NIP

			atasan2Lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, atasan2.ID)
			if err == nil && atasan2Lengkap != nil {
				data.JabatanAtasan2 = strings.ToUpper(atasan2Lengkap.JabatanNama)
			}
		}
	}

	if rootID > 0 {
		kadis, err := s.pegawaiRepo.FindPejabatByEselon(ctx, rootID, 1, 0)
		if err == nil && kadis != nil {
			data.NamaKadis = strings.ToUpper(kadis.Nama)
			data.NIPKadis = kadis.NIP

			kadisLengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, kadis.ID)
			if err == nil && kadisLengkap != nil {
				data.PangkatKadis = kadisLengkap.GolonganPangkat
			}
		}
	}

	if data.JabatanAtasan1 == "" {
		data.JabatanAtasan1 = "-"
	}
	if data.NamaAtasan1 == "" {
		data.NamaAtasan1 = "-"
	}
	if data.NIPAtasan1 == "" {
		data.NIPAtasan1 = "-"
	}
	if data.JabatanAtasan2 == "" {
		data.JabatanAtasan2 = "-"
	}
	if data.NamaAtasan2 == "" {
		data.NamaAtasan2 = "-"
	}
	if data.NIPAtasan2 == "" {
		data.NIPAtasan2 = "-"
	}
	if data.NamaKadis == "" {
		data.NamaKadis = "-"
	}
	if data.PangkatKadis == "" {
		data.PangkatKadis = "-"
	}
	if data.NIPKadis == "" {
		data.NIPKadis = "-"
	}

	return nil
}

// ==========================================
// 7. HELPER: FORMAT NAMA LENGKAP
// ==========================================
func (s *cutiCetakService) formatNamaLengkap(p *entity.Pegawai) string {
	var parts []string
	if p.GelarDepan != "" {
		parts = append(parts, p.GelarDepan)
	}
	parts = append(parts, p.Nama)
	if p.GelarBelakang != "" {
		parts = append(parts, p.GelarBelakang)
	}
	return strings.Join(parts, " ")
}

// ==========================================
// 8. HELPER: FORMAT NOMOR SURAT
// ==========================================
func (s *cutiCetakService) formatNomorSurat(nomorUrut string, tahun int, instansi config.InstansiConfig) string {
	nomorDisplay := nomorUrut
	if nomorDisplay == "" {
		nomorDisplay = "..........."
	}

	return fmt.Sprintf("%s/ %s/%s/%d",
		instansi.KodeKlasifikasiSurat,
		nomorDisplay,
		instansi.KodeInstansiSurat,
		tahun,
	)
}

// ==========================================
// 9. HELPER: BUILD CHECKBOX MAP
// ==========================================
func (s *cutiCetakService) buildCheckboxMap(jenisKode string) map[string]string {
	result := map[string]string{
		"TAHUNAN":         "",
		"BESAR":           "",
		"SAKIT":           "",
		"MELAHIRKAN":      "",
		"ALASAN_PENTING":  "",
		"LUAR_TANGGUNGAN": "",
	}

	if _, ok := result[jenisKode]; ok {
		result[jenisKode] = "v"
	}

	return result
}

// ==========================================
// 10. HELPER: NAMA FILE
// ==========================================
func (s *cutiCetakService) namaFilePegawai(p *entity.Pegawai) string {
	name := strings.TrimSpace(p.NamaPanggilan)
	if name == "" {
		name = p.Nama
	}
	return s.sanitizeFilename(name)
}

func (s *cutiCetakService) sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "-",
		"\\", "-",
		":", "-",
		"*", "",
		"?", "",
		"\"", "",
		"<", "",
		">", "",
		"|", "",
		",", "",
		".", "",
		"'", "",
	)
	cleaned := strings.ToLower(replacer.Replace(strings.TrimSpace(name)))
	return strings.Join(strings.Fields(cleaned), "_")
}
