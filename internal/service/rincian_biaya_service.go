package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/nomorurut"

	"github.com/jackc/pgx/v5"
)

type RincianBiayaService interface {
	Get(ctx context.Context, sppdID int64, actor SppdActor) (*dto.RincianBiayaResponse, error)
	Save(ctx context.Context, sppdID int64, req *dto.RincianBiayaRequest, actor SppdActor) (*dto.RincianBiayaResponse, error)
	Ajukan(ctx context.Context, sppdID int64, actor SppdActor) (*dto.RincianBiayaResponse, error)
	Setujui(ctx context.Context, sppdID int64, actor SppdActor) (*dto.RincianBiayaResponse, error)
	Revisi(ctx context.Context, sppdID int64, req *dto.RevisiRincianRequest, actor SppdActor) (*dto.RincianBiayaResponse, error)
	Dokumen(ctx context.Context, sppdID int64, format string, actor SppdActor) (*bytes.Buffer, string, error)
	DokumenDPR(ctx context.Context, sppdID int64, format string, actor SppdActor) (*bytes.Buffer, string, error)
}

type rincianBiayaService struct {
	repo      repository.RincianBiayaRepository
	sppdRepo  repository.SppdRepository
	instansi  InstansiProvider
	converter converter.Converter
}

type RincianBiayaOption func(*rincianBiayaService)

func WithRincianBiayaConverter(c converter.Converter) RincianBiayaOption {
	return func(s *rincianBiayaService) { s.converter = c }
}

func NewRincianBiayaService(
	repo repository.RincianBiayaRepository,
	sppdRepo repository.SppdRepository,
	instansi InstansiProvider,
	opts ...RincianBiayaOption,
) RincianBiayaService {
	s := &rincianBiayaService{repo: repo, sppdRepo: sppdRepo, instansi: instansi}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func dateStringPtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func parseOptionalDate(value string) (*time.Time, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		return nil, apperror.NewBadRequest("format tanggal harus YYYY-MM-DD")
	}
	return &t, nil
}

func toRincianResponse(r *entity.SppdRincianBiaya, warnings []string) *dto.RincianBiayaResponse {
	if warnings == nil {
		warnings = []string{}
	}
	items := make([]dto.RincianBiayaItemResponse, 0, len(r.Items))
	jumlahRiil := 0
	for _, it := range r.Items {
		if it.IsPengeluaranRiil {
			jumlahRiil++
		}
		items = append(items, dto.RincianBiayaItemResponse{
			ID: it.ID, RincianBiayaID: it.RincianBiayaID, Urutan: it.Urutan,
			UraianBiaya: it.UraianBiaya, Qty: it.Qty, Satuan: it.Satuan,
			TarifSatuan: it.TarifSatuan, Jumlah: it.Jumlah,
			NilaiBuktiRiil: it.NilaiBuktiRiil, Keterangan: it.Keterangan,
			IsPengeluaranRiil: it.IsPengeluaranRiil,
		})
	}
	return &dto.RincianBiayaResponse{
		ID: r.ID, SPPDID: r.SPPDID, KwitansiID: r.KwitansiID,
		TanggalLampiran: sppdTanggalString(r.TanggalLampiran),
		TotalBiaya:      r.TotalBiaya, UangDibayarSemula: r.UangDibayarSemula,
		SisaKurangLebih: r.SisaKurangLebih, KotaTandaTerima: r.KotaTandaTerima,
		TanggalTandaTerima: dateStringPtr(r.TanggalTandaTerima),
		BendaharaPegawaiID: r.BendaharaPegawaiID, BendaharaNama: r.BendaharaNama, BendaharaNIP: r.BendaharaNIP,
		PenerimaPegawaiID: r.PenerimaPegawaiID, PenerimaNama: r.PenerimaNama,
		PenerimaLabelIdentitas:  r.PenerimaLabelIdentitas,
		PenerimaNomorIdentitas:  r.PenerimaNomorIdentitas,
		PenerimaPangkatGolongan: r.PenerimaPangkatGolongan,
		PALabel:                 r.PALabel, PANama: r.PANama, PAPangkatGolongan: r.PAPangkatGolongan, PANIP: r.PANIP,
		Status: r.Status, CatatanRevisi: r.CatatanRevisi, Items: items,
		JumlahItemPengeluaranRiil: jumlahRiil,
		CreatedBy:                 r.CreatedBy, UpdatedBy: r.UpdatedBy,
		CreatedAt: r.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: r.UpdatedAt.Format("2006-01-02 15:04:05"),
		Warnings:  warnings,
	}
}

func (s *rincianBiayaService) getInstansi(ctx context.Context) (*entity.PengaturanInstansi, error) {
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

func (s *rincianBiayaService) defaultRincian(ctx context.Context, sp *entity.Sppd) *entity.SppdRincianBiaya {
	inst, _ := s.getInstansi(ctx)
	r := &entity.SppdRincianBiaya{
		SPPDID:                  sp.ID,
		TanggalLampiran:         sp.TanggalDikeluarkan,
		Status:                  "draft",
		Items:                   []entity.SppdRincianBiayaItem{},
		PALabel:                 sppdString(sp.PALabel, "", "Pengguna Anggaran"),
		PANama:                  strings.TrimSpace(sp.PenandatanganNama),
		PAPangkatGolongan:       rapikanPangkatGolongan(sppdPtrString(sp.PenandatanganPangkat)),
		PANIP:                   strings.TrimSpace(sp.PenandatanganNIP),
		PenerimaPegawaiID:       intPtrCopy(sp.PegawaiID),
		PenerimaNama:            sp.PegawaiNama,
		PenerimaLabelIdentitas:  sppdString(sp.PegawaiLabelIdentitas, "", "NIP"),
		PenerimaNomorIdentitas:  sp.PegawaiNomorIdentitas,
		PenerimaPangkatGolongan: rapikanPangkatGolongan(sppdPtrString(sp.PegawaiPangkatGolongan)),
		KotaTandaTerima:         strings.TrimSpace(inst.Kota),
	}
	if r.PANama == "" && inst != nil {
		r.PANama = strings.TrimSpace(inst.PejabatAtasNama)
	}
	if r.PANIP == "" && inst != nil {
		r.PANIP = strings.TrimSpace(inst.PejabatAtasNIP)
	}
	if r.TanggalLampiran.IsZero() {
		r.TanggalLampiran = time.Now()
	}
	if inst != nil {
		r.BendaharaPegawaiID = inst.BendaharaPegawaiID
		r.BendaharaNama = strings.TrimSpace(inst.BendaharaNama)
		r.BendaharaNIP = strings.TrimSpace(inst.BendaharaNIP)
	}
	return r
}

func intPtrCopy(v int) *int {
	if v <= 0 {
		return nil
	}
	cp := v
	return &cp
}

func (s *rincianBiayaService) getRincianOrError(ctx context.Context, sppdID int64) (*entity.SppdRincianBiaya, error) {
	r, err := s.repo.FindBySPPDID(ctx, sppdID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewBadRequest("rincian biaya belum disimpan")
		}
		return nil, err
	}
	return r, nil
}

func (s *rincianBiayaService) Get(ctx context.Context, sppdID int64, actor SppdActor) (*dto.RincianBiayaResponse, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	sp, err := s.sppdRepo.FindByID(ctx, sppdID)
	if err != nil {
		return nil, mapSppdError(err)
	}
	r, err := s.repo.FindBySPPDID(ctx, sppdID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			r = s.defaultRincian(ctx, sp)
		} else {
			return nil, err
		}
	}
	return toRincianResponse(r, []string{}), nil
}

func (s *rincianBiayaService) Save(ctx context.Context, sppdID int64, req *dto.RincianBiayaRequest, actor SppdActor) (*dto.RincianBiayaResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	if req == nil {
		return nil, apperror.NewBadRequest("data rincian biaya wajib diisi")
	}
	if req.UangDibayarSemula < 0 {
		return nil, apperror.NewBadRequest("uang_dibayar_semula minimal 0")
	}
	sp, err := s.sppdRepo.FindByID(ctx, sppdID)
	if err != nil {
		return nil, mapSppdError(err)
	}
	existing, err := s.repo.FindBySPPDID(ctx, sppdID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if existing != nil && existing.Status != "draft" {
		return nil, apperror.NewConflict("rincian biaya tidak dapat diubah pada status ini")
	}
	tanggalLampiran, err := parseTanggalWajib(req.TanggalLampiran, "tanggal_lampiran")
	if err != nil {
		return nil, err
	}
	tglTT, err := parseOptionalDate(req.TanggalTandaTerima)
	if err != nil {
		return nil, err
	}
	base := s.defaultRincian(ctx, sp)
	if existing != nil {
		*base = *existing
	}
	base.SPPDID = sppdID
	base.TanggalLampiran = tanggalLampiran
	base.UangDibayarSemula = req.UangDibayarSemula
	base.KotaTandaTerima = sppdString(req.KotaTandaTerima, base.KotaTandaTerima, "")
	base.TanggalTandaTerima = tglTT
	if req.BendaharaPegawaiID != nil {
		base.BendaharaPegawaiID = req.BendaharaPegawaiID
	}
	base.BendaharaNama = sppdString(req.BendaharaNama, base.BendaharaNama, "")
	base.BendaharaNIP = sppdString(req.BendaharaNIP, base.BendaharaNIP, "")
	if req.PenerimaPegawaiID != nil {
		base.PenerimaPegawaiID = req.PenerimaPegawaiID
	}
	base.PenerimaNama = sppdString(req.PenerimaNama, base.PenerimaNama, "")
	base.PenerimaLabelIdentitas = sppdString(req.PenerimaLabelIdentitas, base.PenerimaLabelIdentitas, "NIP")
	base.PenerimaNomorIdentitas = sppdString(req.PenerimaNomorIdentitas, base.PenerimaNomorIdentitas, "")
	if req.PenerimaPangkatGolongan != nil {
		base.PenerimaPangkatGolongan = rapikanPangkatGolongan(*req.PenerimaPangkatGolongan)
	}
	base.PALabel = sppdString(req.PALabel, base.PALabel, "Pengguna Anggaran")
	base.PANama = sppdString(req.PANama, base.PANama, "")
	if req.PAPangkatGolongan != nil {
		base.PAPangkatGolongan = rapikanPangkatGolongan(*req.PAPangkatGolongan)
	}
	base.PANIP = sppdString(req.PANIP, base.PANIP, "")
	if existing == nil {
		base.Status = "draft"
		base.CatatanRevisi = ""
		base.CreatedBy = intPtrCopy(actor.UserID)
	} else {
		base.Status = "draft"
	}
	base.UpdatedBy = intPtrCopy(actor.UserID)
	base.Items = make([]entity.SppdRincianBiayaItem, 0, len(req.Items))
	var totalBiaya int64
	for _, it := range req.Items {
		if strings.TrimSpace(it.UraianBiaya) == "" {
			return nil, apperror.NewBadRequest("uraian_biaya wajib diisi")
		}
		if it.Qty <= 0 || math.IsNaN(it.Qty) || math.IsInf(it.Qty, 0) {
			return nil, apperror.NewBadRequest("qty harus lebih dari 0")
		}
		if it.Qty > 99_999_999.99 {
			return nil, apperror.NewBadRequest("qty melebihi batas maksimum 99999999.99")
		}
		if it.TarifSatuan < 0 {
			return nil, apperror.NewBadRequest("tarif_satuan minimal 0")
		}
		if it.NilaiBuktiRiil != nil && *it.NilaiBuktiRiil < 0 {
			return nil, apperror.NewBadRequest("nilai_bukti_riil minimal 0")
		}
		rawJumlah := it.Qty * float64(it.TarifSatuan)
		if math.IsNaN(rawJumlah) || math.IsInf(rawJumlah, 0) || rawJumlah >= float64(math.MaxInt64) {
			return nil, apperror.NewBadRequest("jumlah item melebihi batas maksimum")
		}
		jumlah := int64(math.Round(rawJumlah))
		if jumlah > math.MaxInt64-totalBiaya {
			return nil, apperror.NewBadRequest("total biaya melebihi batas maksimum")
		}
		totalBiaya += jumlah
		base.Items = append(base.Items, entity.SppdRincianBiayaItem{
			UraianBiaya: strings.TrimSpace(it.UraianBiaya),
			Qty:         it.Qty, Satuan: strings.TrimSpace(it.Satuan),
			TarifSatuan: it.TarifSatuan, NilaiBuktiRiil: it.NilaiBuktiRiil,
			Keterangan:        strings.TrimSpace(it.Keterangan),
			IsPengeluaranRiil: it.IsPengeluaranRiil,
		})
	}
	if err := s.repo.Save(ctx, base); err != nil {
		return nil, err
	}
	saved, err := s.repo.FindBySPPDID(ctx, sppdID)
	if err != nil {
		return nil, err
	}
	return toRincianResponse(saved, []string{}), nil
}

func (s *rincianBiayaService) Ajukan(ctx context.Context, sppdID int64, actor SppdActor) (*dto.RincianBiayaResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	r, err := s.getRincianOrError(ctx, sppdID)
	if err != nil {
		return nil, err
	}
	if r.Status != "draft" {
		return nil, apperror.NewConflict("hanya rincian biaya draft yang dapat diajukan")
	}
	if err := s.repo.UpdateStatus(ctx, r.ID, "diajukan", "", actor.UserID); err != nil {
		return nil, err
	}
	return s.Get(ctx, sppdID, actor)
}

func (s *rincianBiayaService) Setujui(ctx context.Context, sppdID int64, actor SppdActor) (*dto.RincianBiayaResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	r, err := s.getRincianOrError(ctx, sppdID)
	if err != nil {
		return nil, err
	}
	if r.Status != "diajukan" {
		return nil, apperror.NewConflict("hanya rincian biaya diajukan yang dapat disetujui")
	}
	if err := s.repo.UpdateStatus(ctx, r.ID, "disetujui", "", actor.UserID); err != nil {
		return nil, err
	}
	return s.Get(ctx, sppdID, actor)
}

func (s *rincianBiayaService) Revisi(ctx context.Context, sppdID int64, req *dto.RevisiRincianRequest, actor SppdActor) (*dto.RincianBiayaResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	catatan := ""
	if req != nil {
		catatan = strings.TrimSpace(req.CatatanRevisi)
	}
	if catatan == "" {
		return nil, apperror.NewBadRequest("catatan revisi wajib diisi")
	}
	r, err := s.getRincianOrError(ctx, sppdID)
	if err != nil {
		return nil, err
	}
	if r.Status != "diajukan" && r.Status != "disetujui" {
		return nil, apperror.NewConflict("status rincian biaya tidak dapat direvisi")
	}
	if err := s.repo.UpdateStatus(ctx, r.ID, "draft", catatan, actor.UserID); err != nil {
		return nil, err
	}
	return s.Get(ctx, sppdID, actor)
}

func (s *rincianBiayaService) Dokumen(ctx context.Context, sppdID int64, format string, actor SppdActor) (*bytes.Buffer, string, error) {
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
	sp, err := s.sppdRepo.FindByID(ctx, sppdID)
	if err != nil {
		return nil, "", mapSppdError(err)
	}
	r, err := s.repo.FindBySPPDID(ctx, sppdID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			r = s.defaultRincian(ctx, sp)
		} else {
			return nil, "", err
		}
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
			slog.Warn("gagal membaca logo instansi untuk rincian biaya", "sppd_id", sppdID, "error", err)
		}
	}
	docx, err := dokumen.RenderRincianBiaya(r, sp, inst, logo)
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate rincian biaya: %w", err)
	}
	base := "rincian_biaya"
	if sp.NomorUrut != nil && *sp.NomorUrut > 0 {
		base += "_" + nomorurut.Format(*sp.NomorUrut)
	} else {
		base += fmt.Sprintf("_%d", sp.ID)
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

func (s *rincianBiayaService) DokumenDPR(ctx context.Context, sppdID int64, format string, actor SppdActor) (*bytes.Buffer, string, error) {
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
	sp, err := s.sppdRepo.FindByID(ctx, sppdID)
	if err != nil {
		return nil, "", mapSppdError(err)
	}
	r, err := s.repo.FindBySPPDID(ctx, sppdID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", apperror.ErrNotFound
		}
		return nil, "", err
	}
	jumlahRiil := 0
	var totalRiil int64
	for _, it := range r.Items {
		if !it.IsPengeluaranRiil {
			continue
		}
		jumlahRiil++
		if it.Jumlah < 0 || it.Jumlah > math.MaxInt64-totalRiil {
			return nil, "", apperror.NewBadRequest("total pengeluaran riil melebihi batas maksimum")
		}
		totalRiil += it.Jumlah
	}
	if jumlahRiil == 0 {
		return nil, "", apperror.NewBadRequest("tidak ada item pengeluaran riil pada rincian biaya ini")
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
			slog.Warn("gagal membaca logo instansi untuk DPR", "sppd_id", sppdID, "error", err)
		}
	}
	docx, err := dokumen.RenderDPR(r, sp, inst, logo)
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate DPR: %w", err)
	}
	base := "dpr"
	if sp.NomorUrut != nil && *sp.NomorUrut > 0 {
		base += "_" + nomorurut.Format(*sp.NomorUrut)
	} else {
		base += fmt.Sprintf("_%d", sp.ID)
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
