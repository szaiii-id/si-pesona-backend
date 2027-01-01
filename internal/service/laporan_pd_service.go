package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/cuti"
	"si-pesona-backend/internal/utils/nomorurut"

	"github.com/jackc/pgx/v5"
)

type LaporanFotoUploadInput struct {
	KeteranganFoto string
	Urutan         int
	NamaAsli       string
	Data           []byte
}

type LaporanPDService interface {
	Get(ctx context.Context, sptID int64, actor SppdActor) (*dto.LaporanPDResponse, error)
	Save(ctx context.Context, sptID int64, req *dto.LaporanPDRequest, actor SppdActor) (*dto.LaporanPDResponse, error)
	UploadFoto(ctx context.Context, sptID int64, input LaporanFotoUploadInput, actor SppdActor) (*dto.LaporanPDResponse, error)
	DeleteFoto(ctx context.Context, sptID, fotoID int64, actor SppdActor) (*dto.LaporanPDResponse, error)
	Dokumen(ctx context.Context, sptID int64, format string, actor SppdActor) (*bytes.Buffer, string, error)
	GetFotoFile(ctx context.Context, sptID, fotoID int64, actor SppdActor) (*entity.LaporanPDFoto, []byte, error)
}

type laporanPDService struct {
	repo           repository.LaporanPDRepository
	suratTugasRepo repository.SuratTugasRepository
	instansi       InstansiProvider
	converter      converter.Converter
	uploadDir      string
}

type LaporanPDOption func(*laporanPDService)

func WithLaporanPDConverter(c converter.Converter) LaporanPDOption {
	return func(s *laporanPDService) { s.converter = c }
}

func NewLaporanPDService(
	repo repository.LaporanPDRepository,
	suratTugasRepo repository.SuratTugasRepository,
	instansi InstansiProvider,
	uploadDir string,
	opts ...LaporanPDOption,
) LaporanPDService {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	s := &laporanPDService{
		repo: repo, suratTugasRepo: suratTugasRepo,
		instansi: instansi, uploadDir: uploadDir,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *laporanPDService) getInstansi(ctx context.Context) (*entity.PengaturanInstansi, error) {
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

func (s *laporanPDService) prefill(ctx context.Context, spt *entity.SuratTugas) *entity.LaporanPD {
	dasar := make([]string, 0, len(spt.Dasar))
	for _, d := range spt.Dasar {
		if v := strings.TrimSpace(d); v != "" {
			dasar = append(dasar, v)
		}
	}
	tempat := strings.TrimSpace(spt.TempatTujuan)
	if tempat == "" {
		tempat = strings.TrimSpace(spt.TujuanDaerah)
	}
	if tempat == "" {
		tempat = strings.TrimSpace(spt.DitetapkanDi)
	}
	tanggal := ""
	if !spt.TanggalSelesai.IsZero() {
		tanggal = cuti.FormatTanggalIndo(spt.TanggalSelesai)
	} else if !spt.TanggalSurat.IsZero() {
		tanggal = cuti.FormatTanggalIndo(spt.TanggalSurat)
	}
	tanggalTempat := tempat
	if tanggal != "" {
		if tanggalTempat != "" {
			tanggalTempat += ", "
		}
		tanggalTempat += tanggal
	}
	peserta := append([]entity.SuratTugasPeserta{}, spt.Peserta...)
	sort.SliceStable(peserta, func(i, j int) bool {
		if peserta[i].Urutan != peserta[j].Urutan {
			return peserta[i].Urutan < peserta[j].Urutan
		}
		return peserta[i].ID < peserta[j].ID
	})
	penandatangan := make([]entity.LaporanPenandatangan, 0, len(peserta))
	for i, p := range peserta {
		urutan := p.Urutan
		if urutan <= 0 {
			urutan = i + 1
		}
		penandatangan = append(penandatangan, entity.LaporanPenandatangan{
			PegawaiID: p.PegawaiID,
			Nama:      p.Nama,
			NIP:       p.NIP,
			Jabatan:   p.Jabatan,
			Urutan:    urutan,
		})
	}
	return &entity.LaporanPD{
		SuratTugasID:         spt.ID,
		DasarItems:           dasar,
		TanggalTempat:        tanggalTempat,
		Keperluan:            strings.TrimSpace(spt.Perihal),
		PenandatanganPeserta: penandatangan,
		Foto:                 []entity.LaporanPDFoto{},
	}
}

func toLaporanResponse(l *entity.LaporanPD) *dto.LaporanPDResponse {
	peserta := make([]dto.LaporanPenandatanganRequest, 0, len(l.PenandatanganPeserta))
	for _, p := range l.PenandatanganPeserta {
		peserta = append(peserta, dto.LaporanPenandatanganRequest{
			PegawaiID: p.PegawaiID, Nama: p.Nama, NIP: p.NIP, Jabatan: p.Jabatan, Urutan: p.Urutan,
		})
	}
	dasar := append([]string{}, l.DasarItems...)
	if dasar == nil {
		dasar = []string{}
	}
	foto := make([]dto.LaporanPDFotoResponse, 0, len(l.Foto))
	for _, f := range l.Foto {
		foto = append(foto, dto.LaporanPDFotoResponse{
			ID: f.ID, LaporanPDID: f.LaporanPDID, Urutan: f.Urutan,
			KeteranganFoto: f.KeteranganFoto, MimeType: f.MimeType,
			UkuranBytes: f.UkuranBytes, CreatedAt: f.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &dto.LaporanPDResponse{
		ID: l.ID, SuratTugasID: l.SuratTugasID,
		DasarItems: dasar, TanggalTempat: l.TanggalTempat, Keperluan: l.Keperluan,
		HasilLaporan: l.HasilLaporan, TindakLanjut: l.TindakLanjut,
		PenandatanganPeserta: peserta, Foto: foto,
		CreatedBy: l.CreatedBy, UpdatedBy: l.UpdatedBy,
		CreatedAt: l.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: l.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *laporanPDService) loadLaporan(ctx context.Context, spt *entity.SuratTugas) (*entity.LaporanPD, error) {
	l, err := s.repo.FindBySuratTugasID(ctx, spt.ID)
	if err == nil {
		return l, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return s.prefill(ctx, spt), nil
	}
	return nil, err
}

func (s *laporanPDService) Get(ctx context.Context, sptID int64, actor SppdActor) (*dto.LaporanPDResponse, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	spt, err := s.suratTugasRepo.FindByID(ctx, sptID)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	l, err := s.loadLaporan(ctx, spt)
	if err != nil {
		return nil, err
	}
	return toLaporanResponse(l), nil
}

func (s *laporanPDService) Save(ctx context.Context, sptID int64, req *dto.LaporanPDRequest, actor SppdActor) (*dto.LaporanPDResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	spt, err := s.suratTugasRepo.FindByID(ctx, sptID)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	l, err := s.loadLaporan(ctx, spt)
	if err != nil {
		return nil, err
	}
	if req != nil {
		if req.DasarItems != nil {
			items := make([]string, 0, len(req.DasarItems))
			for _, d := range req.DasarItems {
				if v := strings.TrimSpace(d); v != "" {
					items = append(items, v)
				}
			}
			l.DasarItems = items
		}
		l.TanggalTempat = sppdString(req.TanggalTempat, l.TanggalTempat, "")
		l.Keperluan = sppdString(req.Keperluan, l.Keperluan, "")
		l.HasilLaporan = sppdString(req.HasilLaporan, l.HasilLaporan, "")
		l.TindakLanjut = sppdString(req.TindakLanjut, l.TindakLanjut, "")
		if req.PenandatanganPeserta != nil {
			peserta := make([]entity.LaporanPenandatangan, 0, len(req.PenandatanganPeserta))
			for i, p := range req.PenandatanganPeserta {
				nama := strings.TrimSpace(p.Nama)
				if nama == "" {
					continue
				}
				urutan := p.Urutan
				if urutan <= 0 {
					urutan = i + 1
				}
				peserta = append(peserta, entity.LaporanPenandatangan{
					PegawaiID: p.PegawaiID, Nama: nama,
					NIP: strings.TrimSpace(p.NIP), Jabatan: strings.TrimSpace(p.Jabatan),
					Urutan: urutan,
				})
			}
			l.PenandatanganPeserta = peserta
		}
	}
	if l.ID == 0 {
		l.CreatedBy = intPtrCopy(actor.UserID)
	}
	l.UpdatedBy = intPtrCopy(actor.UserID)
	if err := s.repo.Save(ctx, l); err != nil {
		return nil, err
	}
	saved, err := s.repo.FindBySuratTugasID(ctx, sptID)
	if err != nil {
		return nil, err
	}
	return toLaporanResponse(saved), nil
}

func (s *laporanPDService) ensureLaporan(ctx context.Context, spt *entity.SuratTugas, actor SppdActor) (*entity.LaporanPD, error) {
	l, err := s.repo.FindBySuratTugasID(ctx, spt.ID)
	if err == nil {
		return l, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	l = s.prefill(ctx, spt)
	l.CreatedBy = intPtrCopy(actor.UserID)
	l.UpdatedBy = intPtrCopy(actor.UserID)
	if err := s.repo.Save(ctx, l); err != nil {
		return nil, err
	}
	return s.repo.FindBySuratTugasID(ctx, spt.ID)
}

func (s *laporanPDService) UploadFoto(ctx context.Context, sptID int64, input LaporanFotoUploadInput, actor SppdActor) (*dto.LaporanPDResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	spt, err := s.suratTugasRepo.FindByID(ctx, sptID)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	l, err := s.ensureLaporan(ctx, spt, actor)
	if err != nil {
		return nil, err
	}
	meta, err := validateFotoLaporanFile(input.NamaAsli, input.Data)
	if err != nil {
		return nil, err
	}
	relPath, err := simpanFileLaporanFoto(s.uploadDir, l.ID, meta.Ext, input.Data)
	if err != nil {
		return nil, err
	}
	f := &entity.LaporanPDFoto{
		LaporanPDID: l.ID, Urutan: input.Urutan,
		KeteranganFoto: strings.TrimSpace(input.KeteranganFoto),
		StoragePath:    relPath, MimeType: meta.MimeType, UkuranBytes: int64(len(input.Data)),
	}
	if err := s.repo.AddFoto(ctx, f); err != nil {
		hapusFileBuktiPerjalanan(s.uploadDir, relPath)
		return nil, err
	}
	updated, err := s.repo.FindBySuratTugasID(ctx, sptID)
	if err != nil {
		return nil, err
	}
	return toLaporanResponse(updated), nil
}

func (s *laporanPDService) DeleteFoto(ctx context.Context, sptID, fotoID int64, actor SppdActor) (*dto.LaporanPDResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	spt, err := s.suratTugasRepo.FindByID(ctx, sptID)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	l, err := s.repo.FindBySuratTugasID(ctx, spt.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	if _, err := s.repo.DeleteFoto(ctx, l.ID, fotoID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	// File fisik sengaja tidak dihapus agar arsip foto SPJ tetap tersedia untuk audit.
	updated, err := s.repo.FindBySuratTugasID(ctx, sptID)
	if err != nil {
		return nil, err
	}
	return toLaporanResponse(updated), nil
}

func (s *laporanPDService) loadFotoData(l *entity.LaporanPD) {
	for i := range l.Foto {
		full, err := resolvePathLampiran(s.uploadDir, l.Foto[i].StoragePath)
		if err != nil {
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		l.Foto[i].Data = data
	}
}

func (s *laporanPDService) Dokumen(ctx context.Context, sptID int64, format string, actor SppdActor) (*bytes.Buffer, string, error) {
	if !actor.CanRead() {
		return nil, "", apperror.ErrForbidden
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "docx"
	}
	if format != "docx" && format != "pdf" {
		return nil, "", apperror.NewBadRequest("format harus docx atau pdf")
	}
	spt, err := s.suratTugasRepo.FindByID(ctx, sptID)
	if err != nil {
		return nil, "", mapSuratTugasError(err)
	}
	l, err := s.loadLaporan(ctx, spt)
	if err != nil {
		return nil, "", err
	}
	s.loadFotoData(l)
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, "", err
	}
	var logo []byte
	if s.instansi != nil {
		if data, err := s.instansi.ReadLogo(ctx); err == nil {
			logo = data
		} else if !errors.Is(err, apperror.ErrNotFound) {
			slog.Warn("gagal membaca logo instansi untuk laporan PD", "surat_tugas_id", sptID, "error", err)
		}
	}
	docx, err := dokumen.RenderLaporanPD(l, spt, inst, logo)
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate laporan PD: %w", err)
	}
	base := "laporan_pd"
	if spt.NomorUrut != nil && *spt.NomorUrut > 0 {
		base += "_" + nomorurut.Format(*spt.NomorUrut)
	} else {
		base += fmt.Sprintf("_%d", spt.ID)
	}
	if format == "docx" {
		return bytes.NewBuffer(docx), base + ".docx", nil
	}
	if s.converter == nil {
		return nil, "", apperror.ErrServiceUnavailable
	}
	pdf, err := s.converter.ConvertDOCXToPDF(ctx, base+".docx", docx)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", apperror.ErrServiceUnavailable, err)
	}
	return bytes.NewBuffer(pdf), base + ".pdf", nil
}

func (s *laporanPDService) GetFotoFile(ctx context.Context, sptID, fotoID int64, actor SppdActor) (*entity.LaporanPDFoto, []byte, error) {
	if !actor.CanRead() {
		return nil, nil, apperror.ErrForbidden
	}
	spt, err := s.suratTugasRepo.FindByID(ctx, sptID)
	if err != nil {
		return nil, nil, mapSuratTugasError(err)
	}
	l, err := s.repo.FindBySuratTugasID(ctx, spt.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, apperror.ErrNotFound
		}
		return nil, nil, err
	}
	var target *entity.LaporanPDFoto
	for i := range l.Foto {
		if l.Foto[i].ID == fotoID {
			cp := l.Foto[i]
			target = &cp
			break
		}
	}
	if target == nil {
		return nil, nil, apperror.ErrNotFound
	}
	full, err := resolvePathLampiran(s.uploadDir, target.StoragePath)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, apperror.ErrNotFound
		}
		return nil, nil, fmt.Errorf("gagal membaca foto laporan: %w", err)
	}
	return target, data, nil
}
