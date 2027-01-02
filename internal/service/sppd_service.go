package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"
	"si-pesona-backend/internal/utils/nomorurut"
	"si-pesona-backend/internal/utils/tanggalwita"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xuri/excelize/v2"
)

type SppdActor struct {
	UserID    int
	PegawaiID int
	Role      string
}

func (a SppdActor) CanManage() bool {
	return a.Role == "admin" || a.Role == "operator"
}

func (a SppdActor) CanRead() bool {
	return a.CanManage() || a.Role == "pimpinan"
}

func (a SppdActor) CanCreateDraft() bool {
	return a.CanManage() || a.Role == "pegawai"
}

type SppdService interface {
	List(ctx context.Context, filter repository.SppdFilter, page, limit int, actor SppdActor) (*dto.SppdListResponse, error)
	GetByID(ctx context.Context, id int64, actor SppdActor) (*dto.SppdResponse, error)
	Create(ctx context.Context, req *dto.SppdRequest, actor SppdActor) (*dto.SppdResponse, error)
	Update(ctx context.Context, id int64, req *dto.SppdRequest, actor SppdActor) (*dto.SppdResponse, error)
	Delete(ctx context.Context, id int64, actor SppdActor) error
	Submit(ctx context.Context, id int64, req *dto.SubmitDokumenRequest, actor SppdActor) (*dto.SppdResponse, error)
	ReturnToDraft(ctx context.Context, id int64, req *dto.ReturnDokumenRequest, actor SppdActor) (*dto.SppdResponse, error)
	Publish(ctx context.Context, id int64, req *dto.PublishNomorSuratRequest, actor SppdActor) (*dto.SppdResponse, error)
	Finish(ctx context.Context, id int64, actor SppdActor) (*dto.SppdResponse, error)
	Cancel(ctx context.Context, id int64, req *dto.BatalSppdRequest, actor SppdActor) (*dto.SppdResponse, error)
	Export(ctx context.Context, tahun int, includeBatal bool, actor SppdActor) (*excelize.File, string, error)
	Dokumen(ctx context.Context, id int64, format, lembar string, actor SppdActor) (*bytes.Buffer, string, error)
	GenerateFromSpt(ctx context.Context, sptID int64, req *dto.GenerateSppdFromSptRequest, actor SppdActor) (*dto.SppdBatchResponse, error)
}

type sppdService struct {
	repo           repository.SppdRepository
	suratTugasRepo repository.SuratTugasRepository
	pegawaiRepo    repository.PegawaiRepository
	instansi       InstansiProvider
	converter      converter.Converter
}

type SppdOption func(*sppdService)

func WithSppdConverter(c converter.Converter) SppdOption {
	return func(s *sppdService) { s.converter = c }
}

func NewSppdService(
	repo repository.SppdRepository,
	suratTugasRepo repository.SuratTugasRepository,
	pegawaiRepo repository.PegawaiRepository,
	instansi InstansiProvider,
	opts ...SppdOption,
) SppdService {
	s := &sppdService{
		repo:           repo,
		suratTugasRepo: suratTugasRepo,
		pegawaiRepo:    pegawaiRepo,
		instansi:       instansi,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func mapSppdError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return apperror.ErrNotFound
	case errors.Is(err, repository.ErrSppdDuplikatAktif):
		return apperror.NewConflict("SPPD aktif untuk pegawai dan SPT tersebut sudah ada")
	case errors.Is(err, repository.ErrSppdJadwalBentrok):
		return apperror.NewConflict("jadwal SPPD beririsan dengan SPPD aktif pegawai")
	case errors.Is(err, repository.ErrSppdState):
		return apperror.NewConflict("status SPPD tidak mengizinkan aksi ini")
	case errors.Is(err, repository.ErrSppdTahunTerkunci):
		return apperror.NewBadRequest("tahun surat tidak dapat diubah setelah SPPD diterbitkan")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return apperror.NewConflict("SPPD aktif atau nomor surat sudah digunakan")
		case "23514":
			return apperror.NewBadRequest("tanggal kembali tidak boleh lebih awal dari tanggal berangkat")
		case "23503":
			return apperror.NewBadRequest("data referensi tidak valid")
		}
	}
	return err
}

func (s *sppdService) getInstansi(ctx context.Context) (*entity.PengaturanInstansi, error) {
	if s.instansi == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	inst, err := s.instansi.GetEntity(ctx)
	if err != nil {
		if errors.Is(err, apperror.ErrNotFound) || errors.Is(err, pgx.ErrNoRows) {
			return &entity.PengaturanInstansi{}, nil
		}
		return nil, err
	}
	if inst == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	return inst, nil
}

func rapikanPangkatGolongan(value string) *string {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil
	}
	v = strings.Trim(v, "/ ")
	if v == "" {
		return nil
	}
	return &v
}

func sppdTanggalString(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func toSppdResponse(sp *entity.Sppd) *dto.SppdResponse {
	pengikut := make([]dto.SppdPengikutResponse, 0, len(sp.Pengikut))
	for _, p := range sp.Pengikut {
		pengikut = append(pengikut, dto.SppdPengikutResponse{
			Nama:         p.Nama,
			TanggalLahir: p.TanggalLahir,
			Keterangan:   p.Keterangan,
		})
	}
	formatted := ""
	if sp.NomorUrut != nil {
		formatted = nomorurut.Format(*sp.NomorUrut)
	}
	return &dto.SppdResponse{
		ID:                     sp.ID,
		NomorSuratID:           sp.NomorSuratID,
		AlasanAudit:            sp.AlasanAudit,
		SubmittedAt:            formatOptionalTime(sp.SubmittedAt),
		SubmittedBy:            sp.SubmittedBy,
		CatatanRevisi:          sp.CatatanRevisi,
		PublishedAt:            formatOptionalTime(sp.PublishedAt),
		PublishedBy:            sp.PublishedBy,
		SuratTugasID:           sp.SuratTugasID,
		PegawaiID:              sp.PegawaiID,
		PengajuPegawaiID:       sp.PengajuPegawaiID,
		TahunSurat:             sp.TahunSurat,
		LembarKe:               sp.LembarKe,
		TanggalDikeluarkan:     sppdTanggalString(sp.TanggalDikeluarkan),
		TempatDikeluarkan:      sp.TempatDikeluarkan,
		PegawaiNama:            sp.PegawaiNama,
		PegawaiLabelIdentitas:  sp.PegawaiLabelIdentitas,
		PegawaiNomorIdentitas:  sp.PegawaiNomorIdentitas,
		PegawaiPangkatGolongan: sp.PegawaiPangkatGolongan,
		PegawaiJabatan:         sp.PegawaiJabatan,
		PegawaiSatuanKerja:     sp.PegawaiSatuanKerja,
		PengajuNama:            sp.PengajuNama,
		PALabel:                sp.PALabel,
		PemberiPerintah:        sp.PemberiPerintah,
		TingkatBiaya:           sp.TingkatBiaya,
		Perihal:                sp.Perihal,
		Maksud:                 sp.Maksud,
		AlatAngkut:             sp.AlatAngkut,
		TempatBerangkat:        sp.TempatBerangkat,
		TempatTujuan:           sp.TempatTujuan,
		LokasiTujuanLengkap:    sp.LokasiTujuanLengkap,
		TanggalBerangkat:       sppdTanggalString(sp.TanggalBerangkat),
		TanggalKembali:         sppdTanggalString(sp.TanggalKembali),
		LamaHari:               sp.LamaHari,
		Pengikut:               pengikut,
		PembebananSKPD:         sp.PembebananSKPD,
		KodeSubKegiatan:        sp.KodeSubKegiatan,
		NamaSubKegiatan:        sp.NamaSubKegiatan,
		KodeRekening:           sp.KodeRekening,
		KeteranganLain:         sp.KeteranganLain,
		PenandatanganLabel:     sp.PenandatanganLabel,
		PenandatanganNama:      sp.PenandatanganNama,
		PenandatanganPangkat:   sp.PenandatanganPangkat,
		PenandatanganNIP:       sp.PenandatanganNIP,
		Status:                 sp.Status,
		AlasanBatal:            sp.AlasanBatal,
		KodeKlasifikasi:        sp.KodeKlasifikasi,
		KodeInstansi:           sp.KodeInstansi,
		TanggalSurat:           sppdTanggalString(sp.TanggalSurat),
		NomorUrut:              sp.NomorUrut,
		NomorUrutFormatted:     formatted,
		NomorLengkap:           sp.NomorLengkap,
		NomorStatus:            sp.NomorStatus,
		CreatedBy:              sp.CreatedBy,
		UpdatedBy:              sp.UpdatedBy,
		CreatedAt:              sp.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:              sp.UpdatedAt.Format("2006-01-02 15:04:05"),
		Warnings:               []string{},
	}
}

func (s *sppdService) warningsFor(ctx context.Context, sp *entity.Sppd) []string {
	warnings := make([]string, 0)
	if sp == nil {
		return warnings
	}
	if sp.TanggalDikeluarkan.After(sp.TanggalBerangkat) {
		warnings = append(warnings, "Tanggal dikeluarkan melewati tanggal berangkat.")
	}
	if ok, err := s.repo.HasActiveCutiOverlap(ctx, sp.PegawaiID, sp.TanggalBerangkat, sp.TanggalKembali); err == nil && ok {
		warnings = append(warnings, "Jadwal perjalanan beririsan dengan pengajuan cuti aktif pegawai.")
	}
	return warnings
}

func sppdString(field string, existing string, fallback string) string {
	if v := strings.TrimSpace(field); v != "" {
		return v
	}
	if v := strings.TrimSpace(existing); v != "" {
		return v
	}
	return strings.TrimSpace(fallback)
}

func (s *sppdService) normalisasiPengikut(items []dto.SppdPengikutRequest) []entity.SppdPengikut {
	out := make([]entity.SppdPengikut, 0, len(items))
	for _, item := range items {
		out = append(out, entity.SppdPengikut{
			Nama:         strings.TrimSpace(item.Nama),
			TanggalLahir: strings.TrimSpace(item.TanggalLahir),
			Keterangan:   strings.TrimSpace(item.Keterangan),
		})
	}
	return out
}

func (s *sppdService) buildEntity(
	ctx context.Context,
	req *dto.SppdRequest,
	inst *entity.PengaturanInstansi,
	existing *entity.Sppd,
) (*entity.Sppd, error) {
	tanggalDikeluarkan, err := parseTanggalWajib(req.TanggalDikeluarkan, "tanggal_dikeluarkan")
	if err != nil {
		return nil, err
	}
	tanggalBerangkat, err := parseTanggalWajib(req.TanggalBerangkat, "tanggal_berangkat")
	if err != nil {
		return nil, err
	}
	tanggalKembali, err := parseTanggalWajib(req.TanggalKembali, "tanggal_kembali")
	if err != nil {
		return nil, err
	}
	if tanggalKembali.Before(tanggalBerangkat) {
		return nil, apperror.NewBadRequest("tanggal_kembali tidak boleh lebih awal dari tanggal_berangkat")
	}
	if v := strings.TrimSpace(req.TanggalSurat); v != "" {
		legacyTanggal, err := parseTanggalWajib(v, "tanggal_surat")
		if err != nil {
			return nil, err
		}
		if !tanggalwita.Equal(legacyTanggal, tanggalDikeluarkan) {
			return nil, apperror.NewBadRequest("tanggal_surat SPPD mengikuti tanggal_dikeluarkan")
		}
	}
	tanggalSurat := tanggalDikeluarkan

	pegawai, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, req.PegawaiID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewBadRequest("pegawai tidak ditemukan")
		}
		return nil, err
	}

	tahun := tanggalwita.Normalize(tanggalDikeluarkan).Year()
	if tahun < 1900 || tahun > 2200 {
		return nil, apperror.NewBadRequest("tahun surat harus antara 1900 dan 2200")
	}

	// Snapshot pegawai.
	namaPegawai := strings.TrimSpace(formatNamaPegawaiLengkap(pegawai))
	if namaPegawai == "" {
		namaPegawai = strings.TrimSpace(pegawai.Nama)
	}
	labelIdentitas := strings.TrimSpace(req.PegawaiLabelIdentitas)
	if labelIdentitas == "" && existing != nil && existing.PegawaiID == req.PegawaiID {
		labelIdentitas = strings.TrimSpace(existing.PegawaiLabelIdentitas)
	}
	if labelIdentitas == "" {
		labelIdentitas = "NIP"
	}
	nomorIdentitas := strings.TrimSpace(req.PegawaiNomorIdentitas)
	if nomorIdentitas == "" && existing != nil && existing.PegawaiID == req.PegawaiID {
		nomorIdentitas = strings.TrimSpace(existing.PegawaiNomorIdentitas)
	}
	if nomorIdentitas == "" {
		nomorIdentitas = strings.TrimSpace(pegawai.NIP)
	}
	var pangkat *string
	if req.PegawaiPangkatGolongan != nil {
		pangkat = rapikanPangkatGolongan(*req.PegawaiPangkatGolongan)
	} else if existing != nil && existing.PegawaiID == req.PegawaiID {
		pangkat = rapikanPangkatGolongan(sppdPtrString(existing.PegawaiPangkatGolongan))
	} else {
		pangkat = rapikanPangkatGolongan(sppdPtrString(gabungPangkatGolongan(pegawai)))
	}
	jabatan := strings.TrimSpace(pegawai.JabatanNama)
	if jabatan == "" && existing != nil && existing.PegawaiID == req.PegawaiID {
		jabatan = strings.TrimSpace(existing.PegawaiJabatan)
	}
	satuanKerja := strings.TrimSpace(pegawai.SatuanKerjaNama)
	if satuanKerja == "" {
		satuanKerja = strings.TrimSpace(inst.Dinas)
	}
	if satuanKerja == "" && existing != nil && existing.PegawaiID == req.PegawaiID {
		satuanKerja = strings.TrimSpace(existing.PegawaiSatuanKerja)
	}

	// Pengaju.
	pengajuID := req.PengajuPegawaiID
	if pengajuID == nil && existing != nil && strings.TrimSpace(req.PengajuNama) == "" {
		pengajuID = existing.PengajuPegawaiID
	}
	pengajuNama := strings.TrimSpace(req.PengajuNama)
	if pengajuNama == "" && pengajuID != nil {
		lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, *pengajuID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, apperror.NewBadRequest("pegawai pengaju/penanggung jawab tidak ditemukan")
			}
			return nil, err
		}
		pengajuNama = strings.TrimSpace(formatNamaPegawaiLengkap(lengkap))
	}
	if pengajuNama == "" && existing != nil {
		pengajuNama = strings.TrimSpace(existing.PengajuNama)
	}

	existingVal := func(fn func(*entity.Sppd) string) string {
		if existing == nil {
			return ""
		}
		return fn(existing)
	}
	paLabel := sppdString(req.PALabel, existingVal(func(e *entity.Sppd) string { return e.PALabel }), strings.TrimSpace(inst.PALabel))
	if paLabel == "" {
		paLabel = "Pengguna Anggaran"
	}
	penandatanganLabel := sppdString(req.PenandatanganLabel,
		existingVal(func(e *entity.Sppd) string { return e.PenandatanganLabel }),
		strings.TrimSpace(inst.PejabatAtasJabatan))
	if penandatanganLabel == "" {
		penandatanganLabel = paLabel
	}
	penandatanganNama := sppdString(req.PenandatanganNama,
		existingVal(func(e *entity.Sppd) string { return e.PenandatanganNama }),
		strings.TrimSpace(inst.PejabatAtasNama))
	penandatanganNIP := sppdString(req.PenandatanganNIP,
		existingVal(func(e *entity.Sppd) string { return e.PenandatanganNIP }),
		strings.TrimSpace(inst.PejabatAtasNIP))
	var penandatanganPangkat *string
	if req.PenandatanganPangkat != nil {
		penandatanganPangkat = rapikanPangkatGolongan(*req.PenandatanganPangkat)
	} else if existing != nil {
		penandatanganPangkat = rapikanPangkatGolongan(sppdPtrString(existing.PenandatanganPangkat))
	}

	perihal := sppdString(req.Perihal, existingVal(func(e *entity.Sppd) string { return e.Perihal }), "Perjalanan Dinas")
	tempatDikeluarkan := sppdString(req.TempatDikeluarkan, existingVal(func(e *entity.Sppd) string { return e.TempatDikeluarkan }), strings.TrimSpace(inst.Kota))
	pemberiPerintah := sppdString(req.PemberiPerintah,
		existingVal(func(e *entity.Sppd) string { return e.PemberiPerintah }),
		strings.TrimSpace(inst.PejabatAtasJabatan))
	if pemberiPerintah == "" {
		pemberiPerintah = strings.TrimSpace(inst.PejabatAtasNama)
	}
	kodeKlasifikasi := strings.TrimSpace(req.KodeKlasifikasi)
	if kodeKlasifikasi == "" && existing != nil {
		kodeKlasifikasi = strings.TrimSpace(existing.KodeKlasifikasi)
	}

	suratTugasID := req.SuratTugasID
	if suratTugasID == nil && existing != nil {
		suratTugasID = existing.SuratTugasID
	}

	status := "draft"
	if existing != nil {
		status = existing.Status
	}

	var pengikut []entity.SppdPengikut
	if req.Pengikut != nil {
		pengikut = s.normalisasiPengikut(req.Pengikut)
	} else if existing != nil {
		pengikut = append([]entity.SppdPengikut{}, existing.Pengikut...)
	} else {
		pengikut = []entity.SppdPengikut{}
	}

	alasanAudit := strings.TrimSpace(req.AlasanAudit)
	if alasanAudit == "" && existing != nil {
		alasanAudit = existing.AlasanAudit
	}
	sp := &entity.Sppd{
		NomorSuratID:           nil,
		AlasanAudit:            alasanAudit,
		SuratTugasID:           suratTugasID,
		PegawaiID:              req.PegawaiID,
		PengajuPegawaiID:       pengajuID,
		TahunSurat:             tahun,
		LembarKe:               sppdString(req.LembarKe, existingVal(func(e *entity.Sppd) string { return e.LembarKe }), ""),
		TanggalDikeluarkan:     tanggalDikeluarkan,
		TempatDikeluarkan:      tempatDikeluarkan,
		PegawaiNama:            namaPegawai,
		PegawaiLabelIdentitas:  labelIdentitas,
		PegawaiNomorIdentitas:  nomorIdentitas,
		PegawaiPangkatGolongan: pangkat,
		PegawaiJabatan:         jabatan,
		PegawaiSatuanKerja:     satuanKerja,
		PengajuNama:            pengajuNama,
		PALabel:                paLabel,
		PemberiPerintah:        pemberiPerintah,
		TingkatBiaya:           sppdString(req.TingkatBiaya, existingVal(func(e *entity.Sppd) string { return e.TingkatBiaya }), ""),
		Perihal:                perihal,
		Maksud:                 sppdString(req.Maksud, existingVal(func(e *entity.Sppd) string { return e.Maksud }), ""),
		AlatAngkut:             sppdString(req.AlatAngkut, existingVal(func(e *entity.Sppd) string { return e.AlatAngkut }), ""),
		TempatBerangkat:        sppdString(req.TempatBerangkat, existingVal(func(e *entity.Sppd) string { return e.TempatBerangkat }), ""),
		TempatTujuan:           sppdString(req.TempatTujuan, existingVal(func(e *entity.Sppd) string { return e.TempatTujuan }), ""),
		LokasiTujuanLengkap:    sppdString(req.LokasiTujuanLengkap, existingVal(func(e *entity.Sppd) string { return e.LokasiTujuanLengkap }), ""),
		TanggalBerangkat:       tanggalBerangkat,
		TanggalKembali:         tanggalKembali,
		LamaHari:               int(tanggalKembali.Sub(tanggalBerangkat).Hours()/24) + 1,
		Pengikut:               pengikut,
		PembebananSKPD:         sppdString(req.PembebananSKPD, existingVal(func(e *entity.Sppd) string { return e.PembebananSKPD }), ""),
		KodeSubKegiatan:        sppdString(req.KodeSubKegiatan, existingVal(func(e *entity.Sppd) string { return e.KodeSubKegiatan }), ""),
		NamaSubKegiatan:        sppdString(req.NamaSubKegiatan, existingVal(func(e *entity.Sppd) string { return e.NamaSubKegiatan }), ""),
		KodeRekening:           sppdString(req.KodeRekening, existingVal(func(e *entity.Sppd) string { return e.KodeRekening }), ""),
		KeteranganLain:         sppdString(req.KeteranganLain, existingVal(func(e *entity.Sppd) string { return e.KeteranganLain }), ""),
		PenandatanganLabel:     penandatanganLabel,
		PenandatanganNama:      penandatanganNama,
		PenandatanganPangkat:   penandatanganPangkat,
		PenandatanganNIP:       penandatanganNIP,
		Status:                 status,
		KodeKlasifikasi:        kodeKlasifikasi,
		TanggalSurat:           tanggalSurat,
	}
	if existing != nil {
		sp.NomorSuratID = existing.NomorSuratID
		sp.KodeInstansi = existing.KodeInstansi
		sp.CreatedBy = existing.CreatedBy
		sp.SubmittedAt = existing.SubmittedAt
		sp.SubmittedBy = existing.SubmittedBy
		sp.CatatanRevisi = existing.CatatanRevisi
		sp.PublishedAt = existing.PublishedAt
		sp.PublishedBy = existing.PublishedBy
		sp.NomorUrut = existing.NomorUrut
		sp.NomorLengkap = existing.NomorLengkap
		sp.NomorStatus = existing.NomorStatus
		sp.KodeKlasifikasi = kodeKlasifikasi
	}
	return sp, nil
}

func sppdPtrString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func (s *sppdService) List(ctx context.Context, filter repository.SppdFilter, page, limit int, actor SppdActor) (*dto.SppdListResponse, error) {
	if !actor.CanRead() && !isPegawai(actor.Role) {
		return nil, apperror.ErrForbidden
	}
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if filter.Tahun != nil && (*filter.Tahun < 1900 || *filter.Tahun > 2200) {
		return nil, apperror.NewBadRequest("tahun tidak valid")
	}
	if filter.Bulan < 0 || filter.Bulan > 12 {
		return nil, apperror.NewBadRequest("bulan tidak valid")
	}
	if st := strings.TrimSpace(filter.Status); st != "" && st != "draft" && st != "terbit" && st != "selesai" && st != "batal" {
		return nil, apperror.NewBadRequest("status tidak valid")
	}
	if isPegawai(actor.Role) {
		filter.VisibleUserID = actor.UserID
		filter.VisiblePegawaiID = actor.PegawaiID
	}
	filter.IncludeBatal = true
	filter.IncludeDraft = true
	filter.Limit = limit
	filter.Offset = (page - 1) * limit
	list, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, mapSppdError(err)
	}
	data := make([]dto.SppdResponse, 0, len(list))
	for _, sp := range list {
		data = append(data, *toSppdResponse(sp))
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.SppdListResponse{
		Data: data,
		Pagination: dto.Pagination{
			Page: page, Limit: limit, Total: total, TotalPages: totalPages,
		},
	}, nil
}

func ensureSppdAccess(sp *entity.Sppd, actor SppdActor) error {
	if actor.CanRead() {
		return nil
	}
	if !isPegawai(actor.Role) {
		return apperror.ErrForbidden
	}
	if actor.UserID > 0 && sp.CreatedBy != nil && *sp.CreatedBy == actor.UserID {
		return nil
	}
	if actor.PegawaiID > 0 && sp.PengajuPegawaiID != nil && *sp.PengajuPegawaiID == actor.PegawaiID {
		return nil
	}
	if actor.PegawaiID > 0 && sp.PegawaiID == actor.PegawaiID {
		return nil
	}
	return apperror.ErrForbidden
}

func (s *sppdService) GetByID(ctx context.Context, id int64, actor SppdActor) (*dto.SppdResponse, error) {
	sp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSppdError(err)
	}
	if err := ensureSppdAccess(sp, actor); err != nil {
		return nil, err
	}
	res := toSppdResponse(sp)
	res.Warnings = s.warningsFor(ctx, sp)
	return res, nil
}

func (s *sppdService) Create(ctx context.Context, req *dto.SppdRequest, actor SppdActor) (*dto.SppdResponse, error) {
	if !actor.CanCreateDraft() {
		return nil, apperror.ErrForbidden
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	sp, err := s.buildEntity(ctx, req, inst, nil)
	if err != nil {
		return nil, err
	}
	if actor.UserID > 0 {
		uid := actor.UserID
		sp.CreatedBy = &uid
		sp.UpdatedBy = &uid
	}
	if err := s.repo.Create(ctx, sp); err != nil {
		return nil, mapSppdError(err)
	}
	created, err := s.repo.FindByID(ctx, sp.ID)
	if err != nil {
		return nil, mapSppdError(err)
	}
	res := toSppdResponse(created)
	res.Warnings = s.warningsFor(ctx, created)
	return res, nil
}

func (s *sppdService) Update(ctx context.Context, id int64, req *dto.SppdRequest, actor SppdActor) (*dto.SppdResponse, error) {
	if !actor.CanCreateDraft() {
		return nil, apperror.ErrForbidden
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSppdError(err)
	}
	if existing.Status == "batal" {
		return nil, apperror.NewConflict("SPPD yang dibatalkan tidak dapat diubah")
	}
	if existing.SubmittedAt != nil {
		return nil, apperror.NewConflict("draft yang sudah diajukan terkunci; minta operator mengembalikan ke draft")
	}
	if isPegawai(actor.Role) {
		if existing.Status != "draft" || existing.CreatedBy == nil || *existing.CreatedBy != actor.UserID {
			return nil, apperror.ErrForbidden
		}
	}
	if !actor.CanManage() && existing.Status != "draft" {
		return nil, apperror.ErrForbidden
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	sp, err := s.buildEntity(ctx, req, inst, existing)
	if err != nil {
		return nil, err
	}
	issued := existing.Status == "terbit" || existing.Status == "selesai"
	if issued {
		if sp.TahunSurat != existing.TahunSurat ||
			!tanggalwita.Equal(sp.TanggalDikeluarkan, existing.TanggalDikeluarkan) ||
			strings.TrimSpace(sp.KodeKlasifikasi) != strings.TrimSpace(existing.KodeKlasifikasi) {
			return nil, apperror.NewBadRequest("tanggal dikeluarkan, tahun, dan kode klasifikasi terkunci setelah SPPD diterbitkan")
		}
	}
	sp.ID = id
	sp.UpdatedBy = nil
	if actor.UserID > 0 {
		uid := actor.UserID
		sp.UpdatedBy = &uid
	}
	if err := s.repo.Update(ctx, sp); err != nil {
		return nil, mapSppdError(err)
	}
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSppdError(err)
	}
	res := toSppdResponse(updated)
	res.Warnings = s.warningsFor(ctx, updated)
	return res, nil
}

func (s *sppdService) Delete(ctx context.Context, id int64, actor SppdActor) error {
	if !actor.CanCreateDraft() {
		return apperror.ErrForbidden
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapSppdError(err)
	}
	if existing.Status != "draft" {
		return apperror.NewConflict("hanya SPPD draft yang dapat dihapus")
	}
	if existing.SubmittedAt != nil {
		return apperror.NewConflict("draft yang sudah diajukan tidak dapat dihapus")
	}
	if isPegawai(actor.Role) && (existing.CreatedBy == nil || *existing.CreatedBy != actor.UserID) {
		return apperror.ErrForbidden
	}
	if err := s.repo.SoftDelete(ctx, id, actor.UserID); err != nil {
		return mapSppdError(err)
	}
	return nil
}

func (s *sppdService) Submit(ctx context.Context, id int64, req *dto.SubmitDokumenRequest, actor SppdActor) (*dto.SppdResponse, error) {
	if !actor.CanCreateDraft() {
		return nil, apperror.ErrForbidden
	}
	sp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSppdError(err)
	}
	if sp.Status != "draft" {
		return nil, apperror.NewConflict("hanya draft yang dapat diajukan")
	}
	if sp.SubmittedAt != nil {
		return nil, apperror.NewConflict("draft sudah diajukan")
	}
	if isPegawai(actor.Role) && (sp.CreatedBy == nil || *sp.CreatedBy != actor.UserID) {
		return nil, apperror.ErrForbidden
	}
	alasan := strings.TrimSpace(sp.AlasanAudit)
	if req != nil && strings.TrimSpace(req.AlasanAudit) != "" {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	decision := EvaluateTemporal(sp.TanggalDikeluarkan, &sp.TanggalBerangkat)
	if decision.NeedsAuditReason() && alasan == "" {
		return nil, apperror.NewBadRequest("alasan_audit wajib diisi untuk backdate atau penugasan susulan")
	}
	lr, ok := s.repo.(interface {
		Submit(context.Context, int64, int, string) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := lr.Submit(ctx, id, actor.UserID, alasan); err != nil {
		return nil, mapSppdError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *sppdService) ReturnToDraft(ctx context.Context, id int64, req *dto.ReturnDokumenRequest, actor SppdActor) (*dto.SppdResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	sp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSppdError(err)
	}
	if sp.Status != "draft" || sp.SubmittedAt == nil {
		return nil, apperror.NewConflict("hanya draft yang sudah diajukan yang dapat dikembalikan")
	}
	catatan := ""
	if req != nil {
		catatan = strings.TrimSpace(req.CatatanRevisi)
	}
	if catatan == "" {
		return nil, apperror.NewBadRequest("catatan_revisi wajib diisi")
	}
	lr, ok := s.repo.(interface {
		ReturnToDraft(context.Context, int64, int, string) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := lr.ReturnToDraft(ctx, id, actor.UserID, catatan); err != nil {
		return nil, mapSppdError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *sppdService) Publish(ctx context.Context, id int64, req *dto.PublishNomorSuratRequest, actor SppdActor) (*dto.SppdResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	sp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSppdError(err)
	}
	if sp.Status != "draft" {
		return nil, apperror.NewConflict("hanya SPPD draft yang dapat diterbitkan")
	}
	alasan := strings.TrimSpace(sp.AlasanAudit)
	if req != nil && strings.TrimSpace(req.AlasanAudit) != "" {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	decision, err := validateTemporalPublish(actor.Role, sp.TanggalDikeluarkan, &sp.TanggalBerangkat, alasan)
	if err != nil {
		return nil, err
	}
	lr, ok := s.repo.(interface {
		PublishWithAudit(context.Context, int64, int, string, bool, bool) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := lr.PublishWithAudit(ctx, id, actor.UserID, alasan, decision.IsBackdate, decision.IsSusulan); err != nil {
		return nil, mapSppdError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *sppdService) Finish(ctx context.Context, id int64, actor SppdActor) (*dto.SppdResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	if err := s.repo.Finish(ctx, id, actor.UserID); err != nil {
		return nil, mapSppdError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *sppdService) Cancel(ctx context.Context, id int64, req *dto.BatalSppdRequest, actor SppdActor) (*dto.SppdResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	alasan := ""
	if req != nil {
		alasan = strings.TrimSpace(req.AlasanBatal)
	}
	if alasan == "" {
		return nil, apperror.NewBadRequest("alasan batal wajib diisi")
	}
	sp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSppdError(err)
	}
	if sp.Status != "terbit" && sp.Status != "selesai" {
		return nil, apperror.NewConflict("hanya SPPD terbit atau selesai yang dapat dibatalkan")
	}
	if err := s.repo.Cancel(ctx, id, alasan, actor.UserID); err != nil {
		return nil, mapSppdError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *sppdService) Export(ctx context.Context, tahun int, includeBatal bool, actor SppdActor) (*excelize.File, string, error) {
	if !actor.CanRead() {
		return nil, "", apperror.ErrForbidden
	}
	if tahun == 0 {
		tahun = tanggalwita.Today().Year()
	}
	if tahun < 1900 || tahun > 2200 {
		return nil, "", apperror.NewBadRequest("tahun harus antara 1900 dan 2200")
	}
	list, err := s.repo.FindAllForExport(ctx, repository.SppdFilter{
		Tahun:        &tahun,
		IncludeBatal: includeBatal,
		IncludeDraft: false,
	})
	if err != nil {
		return nil, "", mapSppdError(err)
	}
	f, err := excelutil.BuildSppdExportFile(tahun, enrichSppdExportRows(ctx, s.pegawaiRepo, list))
	if err != nil {
		return nil, "", err
	}
	return f, fmt.Sprintf("SPPD_%d.xlsx", tahun), nil
}

func enrichSppdExportRows(ctx context.Context, pegawaiRepo repository.PegawaiRepository, list []*entity.Sppd) []*entity.Sppd {
	out := make([]*entity.Sppd, 0, len(list))
	if pegawaiRepo == nil {
		return list
	}
	cache := map[int]*entity.PegawaiLengkap{}
	lookup := func(id int) *entity.PegawaiLengkap {
		if id <= 0 {
			return nil
		}
		if v, ok := cache[id]; ok {
			return v
		}
		v, err := pegawaiRepo.FindPegawaiLengkap(ctx, id)
		if err != nil {
			v = nil
		}
		cache[id] = v
		return v
	}
	for _, sp := range list {
		if sp == nil {
			continue
		}
		cp := *sp
		if pelaksana := lookup(sp.PegawaiID); pelaksana != nil {
			if nama := strings.TrimSpace(pelaksana.NamaPanggilan); nama != "" {
				cp.PegawaiNama = nama
			}
		}
		keterangan := strings.TrimSpace(sp.PengajuNama)
		if sp.PengajuPegawaiID != nil && *sp.PengajuPegawaiID > 0 {
			if pengaju := lookup(*sp.PengajuPegawaiID); pengaju != nil {
				if label := formatNamaPanggilanBidang(pengaju); label != "" {
					keterangan = label
				}
			}
		}
		cp.KeteranganLain = keterangan
		out = append(out, &cp)
	}
	return out
}

func (s *sppdService) Dokumen(ctx context.Context, id int64, format, lembar string, actor SppdActor) (*bytes.Buffer, string, error) {
	if !actor.CanRead() && !isPegawai(actor.Role) {
		return nil, "", apperror.ErrForbidden
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "docx"
	}
	if format != "docx" && format != "pdf" {
		return nil, "", apperror.NewBadRequest("format harus docx atau pdf")
	}
	lembar = strings.ToLower(strings.TrimSpace(lembar))
	if lembar == "" {
		lembar = "1"
	}
	if lembar != "1" && lembar != "2" && lembar != "all" {
		return nil, "", apperror.NewBadRequest("lembar harus 1, 2, atau all")
	}
	sp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, "", mapSppdError(err)
	}
	if err := ensureSppdAccess(sp, actor); err != nil {
		return nil, "", err
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, "", err
	}
	var logo []byte
	if s.instansi != nil {
		if data, err := s.instansi.ReadLogo(ctx); err == nil {
			logo = data
		} else if !errors.Is(err, apperror.ErrNotFound) {
			slog.Warn("gagal membaca logo instansi untuk cetak SPPD", "id", id, "error", err)
		}
	}
	var docxBytes []byte
	switch lembar {
	case "1":
		docxBytes, err = dokumen.RenderSppd(sp, inst, logo)
	case "2":
		docxBytes, err = dokumen.RenderSppdLembar2(sp, inst)
	case "all":
		docxBytes, err = dokumen.RenderSppdLengkap(sp, inst, logo)
	}
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate SPPD: %w", err)
	}
	baseName := "sppd"
	if sp.NomorUrut != nil && *sp.NomorUrut > 0 {
		baseName += "_" + nomorurut.Format(*sp.NomorUrut)
	} else {
		baseName += fmt.Sprintf("_%d", sp.ID)
	}
	switch lembar {
	case "2":
		baseName += "-lembar-2"
	case "all":
		baseName += "-lengkap"
	}
	if format == "docx" {
		return bytes.NewBuffer(docxBytes), baseName + ".docx", nil
	}
	if s.converter == nil {
		return nil, "", apperror.ErrServiceUnavailable
	}
	pdf, err := s.converter.ConvertDOCXToPDF(ctx, baseName+".docx", docxBytes)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", apperror.ErrServiceUnavailable, err)
	}
	return bytes.NewBuffer(pdf), baseName + ".pdf", nil
}

func (s *sppdService) GenerateFromSpt(
	ctx context.Context,
	sptID int64,
	req *dto.GenerateSppdFromSptRequest,
	actor SppdActor,
) (*dto.SppdBatchResponse, error) {
	if !actor.CanCreateDraft() {
		return nil, apperror.ErrForbidden
	}
	spt, err := s.suratTugasRepo.FindByID(ctx, sptID)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	if spt.Status != "terbit" {
		return nil, apperror.NewConflict("SPPD hanya dapat dibuat dari SPT yang sudah terbit")
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil {
		req = &dto.GenerateSppdFromSptRequest{}
	}

	peserta := append([]entity.SuratTugasPeserta{}, spt.Peserta...)
	sort.SliceStable(peserta, func(i, j int) bool {
		if peserta[i].Urutan != peserta[j].Urutan {
			return peserta[i].Urutan < peserta[j].Urutan
		}
		return peserta[i].ID < peserta[j].ID
	})

	validIDs := map[int]bool{}
	for _, p := range peserta {
		if p.PegawaiID != nil && *p.PegawaiID > 0 {
			validIDs[*p.PegawaiID] = true
		}
	}
	selected := map[int]bool{}
	if len(req.PegawaiIDs) == 0 {
		for _, p := range peserta {
			if p.PegawaiID != nil && *p.PegawaiID > 0 {
				selected[*p.PegawaiID] = true
			}
		}
	} else {
		for _, id := range req.PegawaiIDs {
			if !validIDs[id] {
				return nil, apperror.NewBadRequest("pegawai_id tidak termasuk peserta SPT")
			}
			selected[id] = true
		}
	}
	orderedIDs := make([]int, 0, len(selected))
	picked := map[int]bool{}
	for _, p := range peserta {
		if p.PegawaiID == nil {
			continue
		}
		id := *p.PegawaiID
		if selected[id] && !picked[id] {
			picked[id] = true
			orderedIDs = append(orderedIDs, id)
		}
	}
	if len(orderedIDs) == 0 {
		return nil, apperror.NewBadRequest("tidak ada peserta SPT yang dipilih")
	}

	tanggalDikeluarkan := spt.TanggalSurat
	if v := strings.TrimSpace(req.TanggalDikeluarkan); v != "" {
		tanggalDikeluarkan, err = parseTanggalWajib(v, "tanggal_dikeluarkan")
		if err != nil {
			return nil, err
		}
	}
	if v := strings.TrimSpace(req.TanggalSurat); v != "" {
		legacyTanggal, err := parseTanggalWajib(v, "tanggal_surat")
		if err != nil {
			return nil, err
		}
		if !tanggalwita.Equal(legacyTanggal, tanggalDikeluarkan) {
			return nil, apperror.NewBadRequest("tanggal_surat SPPD mengikuti tanggal_dikeluarkan")
		}
	}
	tanggalBerangkat := spt.TanggalMulai
	if v := strings.TrimSpace(req.TanggalBerangkat); v != "" {
		tanggalBerangkat, err = parseTanggalWajib(v, "tanggal_berangkat")
		if err != nil {
			return nil, err
		}
	}
	tanggalKembali := spt.TanggalSelesai
	if v := strings.TrimSpace(req.TanggalKembali); v != "" {
		tanggalKembali, err = parseTanggalWajib(v, "tanggal_kembali")
		if err != nil {
			return nil, err
		}
	}
	pengajuNama := strings.TrimSpace(req.PengajuNama)
	if pengajuNama == "" && spt.PengajuNama != nil {
		pengajuNama = strings.TrimSpace(*spt.PengajuNama)
	}
	pengajuID := req.PengajuPegawaiID
	if pengajuID == nil {
		pengajuID = spt.PengajuPegawaiID
	}
	tempatBerangkat := strings.TrimSpace(req.TempatBerangkat)
	if tempatBerangkat == "" {
		tempatBerangkat = strings.TrimSpace(spt.DitetapkanDi)
	}
	if tempatBerangkat == "" {
		tempatBerangkat = strings.TrimSpace(inst.Kota)
	}
	tempatTujuan := strings.TrimSpace(req.TempatTujuan)
	if tempatTujuan == "" {
		tempatTujuan = strings.TrimSpace(spt.TempatTujuan)
	}
	lokasiTujuan := strings.TrimSpace(req.LokasiTujuanLengkap)
	if lokasiTujuan == "" {
		lokasiTujuan = strings.TrimSpace(spt.TujuanDaerah)
	}
	perihal := strings.TrimSpace(req.Perihal)
	if perihal == "" {
		perihal = strings.TrimSpace(spt.Perihal)
	}
	tempatDikeluarkan := strings.TrimSpace(req.TempatDikeluarkan)
	if tempatDikeluarkan == "" {
		tempatDikeluarkan = strings.TrimSpace(spt.DitetapkanDi)
	}
	maksud := strings.TrimSpace(req.Maksud)
	if maksud == "" {
		maksud = strings.TrimSpace(spt.Perihal)
	}

	entities := make([]*entity.Sppd, 0, len(orderedIDs))
	warningsByIndex := make([][]string, 0, len(orderedIDs))
	for _, pegawaiID := range orderedIDs {
		spReq := &dto.SppdRequest{
			PegawaiID:             pegawaiID,
			SuratTugasID:          &spt.ID,
			TahunSurat:            req.TahunSurat,
			KodeKlasifikasi:       req.KodeKlasifikasi,
			Perihal:               perihal,
			LembarKe:              req.LembarKe,
			TanggalSurat:          "",
			TanggalDikeluarkan:    sppdTanggalString(tanggalDikeluarkan),
			TempatDikeluarkan:     tempatDikeluarkan,
			PengajuPegawaiID:      pengajuID,
			PengajuNama:           pengajuNama,
			PALabel:               req.PALabel,
			PemberiPerintah:       req.PemberiPerintah,
			TingkatBiaya:          req.TingkatBiaya,
			Maksud:                maksud,
			AlatAngkut:            req.AlatAngkut,
			TempatBerangkat:       tempatBerangkat,
			TempatTujuan:          tempatTujuan,
			LokasiTujuanLengkap:   lokasiTujuan,
			TanggalBerangkat:      sppdTanggalString(tanggalBerangkat),
			TanggalKembali:        sppdTanggalString(tanggalKembali),
			Pengikut:              req.Pengikut,
			PembebananSKPD:        req.PembebananSKPD,
			KodeSubKegiatan:       req.KodeSubKegiatan,
			NamaSubKegiatan:       req.NamaSubKegiatan,
			KodeRekening:          req.KodeRekening,
			KeteranganLain:        req.KeteranganLain,
			PegawaiLabelIdentitas: req.PegawaiLabelIdentitas,
			PenandatanganLabel:    req.PenandatanganLabel,
			PenandatanganNama:     req.PenandatanganNama,
			PenandatanganPangkat:  req.PenandatanganPangkat,
			PenandatanganNIP:      req.PenandatanganNIP,
			Status:                "draft",
		}
		sp, err := s.buildEntity(ctx, spReq, inst, nil)
		if err != nil {
			return nil, err
		}
		if actor.UserID > 0 {
			uid := actor.UserID
			sp.CreatedBy = &uid
			sp.UpdatedBy = &uid
		}
		entities = append(entities, sp)
		warningsByIndex = append(warningsByIndex, s.warningsFor(ctx, sp))
	}

	if err := s.repo.CreateBatch(ctx, entities); err != nil {
		return nil, mapSppdError(err)
	}

	data := make([]dto.SppdResponse, 0, len(entities))
	globalWarnings := make([]string, 0)
	seenWarning := map[string]bool{}
	for i, sp := range entities {
		res := toSppdResponse(sp)
		res.Warnings = warningsByIndex[i]
		data = append(data, *res)
		for _, w := range warningsByIndex[i] {
			msg := fmt.Sprintf("%s: %s", strings.TrimSpace(sp.PegawaiNama), w)
			if !seenWarning[msg] {
				seenWarning[msg] = true
				globalWarnings = append(globalWarnings, msg)
			}
		}
	}
	return &dto.SppdBatchResponse{Data: data, Warnings: globalWarnings}, nil
}
