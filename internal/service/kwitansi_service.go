package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type KwitansiService interface {
	List(ctx context.Context, filter repository.KwitansiFilter, page, limit int, actor SppdActor) (*dto.KwitansiListResponse, error)
	GetByID(ctx context.Context, id int64, actor SppdActor) (*dto.KwitansiResponse, error)
	Create(ctx context.Context, req *dto.KwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error)
	Update(ctx context.Context, id int64, req *dto.KwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error)
	SetRincian(ctx context.Context, id int64, req *dto.SetKwitansiRincianRequest, actor SppdActor) (*dto.KwitansiResponse, error)
	VerifikasiPPK(ctx context.Context, id int64, actor SppdActor) (*dto.KwitansiResponse, error)
	SetujuiPA(ctx context.Context, id int64, actor SppdActor) (*dto.KwitansiResponse, error)
	Lunaskan(ctx context.Context, id int64, req *dto.LunaskanKwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error)
	Batal(ctx context.Context, id int64, req *dto.BatalKwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error)
	Dokumen(ctx context.Context, id int64, format string, actor SppdActor) (*bytes.Buffer, string, error)
}

type kwitansiService struct {
	repo        repository.KwitansiRepository
	rincianRepo repository.RincianBiayaRepository
	sppdRepo    repository.SppdRepository
	instansi    InstansiProvider
	converter   converter.Converter
}

type KwitansiOption func(*kwitansiService)

func WithKwitansiConverter(c converter.Converter) KwitansiOption {
	return func(s *kwitansiService) { s.converter = c }
}

func NewKwitansiService(
	repo repository.KwitansiRepository,
	rincianRepo repository.RincianBiayaRepository,
	sppdRepo repository.SppdRepository,
	instansi InstansiProvider,
	opts ...KwitansiOption,
) KwitansiService {
	s := &kwitansiService{repo: repo, rincianRepo: rincianRepo, sppdRepo: sppdRepo, instansi: instansi}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *kwitansiService) getInstansi(ctx context.Context) (*entity.PengaturanInstansi, error) {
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

func mapKwitansiError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return apperror.ErrNotFound
	case errors.Is(err, repository.ErrKwitansiStatus):
		return apperror.NewConflict("status kwitansi tidak mengizinkan aksi ini")
	case errors.Is(err, repository.ErrKwitansiRincianTerpakai):
		return apperror.NewBadRequest("rincian biaya sudah tertaut kwitansi lain")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "23514", "23503":
			return apperror.NewBadRequest("data kwitansi tidak memenuhi validasi")
		}
	}
	return err
}

func uniqueIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func toKwitansiResponse(k *entity.Kwitansi) *dto.KwitansiResponse {
	ids := append([]int64{}, k.RincianBiayaIDs...)
	if ids == nil {
		ids = []int64{}
	}
	return &dto.KwitansiResponse{
		ID: k.ID, TahunAnggaran: k.TahunAnggaran,
		KodeRekening: k.KodeRekening, KodeSubKegiatan: k.KodeSubKegiatan, NamaSubKegiatan: k.NamaSubKegiatan,
		NoBKU: k.NoBKU, TanggalBKU: dateStringPtr(k.TanggalBKU),
		SudahTerimaDari: k.SudahTerimaDari, Keperluan: k.Keperluan,
		JumlahUang: k.JumlahUang, PPN: k.PPN, Sisa: k.Sisa, PPh: k.PPh, JumlahDibayarkan: k.JumlahDibayarkan,
		KotaKwitansi: k.KotaKwitansi, TanggalKwitansi: dateStringPtr(k.TanggalKwitansi),
		TanggalLunas:       dateStringPtr(k.TanggalLunas),
		BendaharaPegawaiID: k.BendaharaPegawaiID, BendaharaNama: k.BendaharaNama, BendaharaNIP: k.BendaharaNIP,
		PenerimaPegawaiID: k.PenerimaPegawaiID, PenerimaNama: k.PenerimaNama,
		PenerimaLabelIdentitas:  k.PenerimaLabelIdentitas,
		PenerimaNomorIdentitas:  k.PenerimaNomorIdentitas,
		PenerimaPangkatGolongan: k.PenerimaPangkatGolongan,
		PALabel:                 k.PALabel, PANama: k.PANama, PAPangkatGolongan: k.PAPangkatGolongan, PANIP: k.PANIP,
		PPTKPegawaiID: k.PPTKPegawaiID, PPTKNama: k.PPTKNama, PPTKNIP: k.PPTKNIP,
		TampilkanKotakParafPPK: k.TampilkanKotakParafPPK,
		Status:                 k.Status, AlasanBatal: k.AlasanBatal,
		RincianBiayaIDs: ids,
		CreatedBy:       k.CreatedBy, UpdatedBy: k.UpdatedBy,
		CreatedAt: k.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: k.UpdatedAt.Format("2006-01-02 15:04:05"),
		Warnings:  []string{},
	}
}

type kwitansiRincianMeta struct {
	Rincians     []*entity.SppdRincianBiaya
	FirstSPPD    *entity.Sppd
	Tahun        int
	KodeSub      string
	KodeRekening string
	NamaSub      string
	Total        int64
}

func (s *kwitansiService) validateRincianIDs(ctx context.Context, ids []int64, excludeKwitansiID int64) (*kwitansiRincianMeta, error) {
	uniq := uniqueIDs(ids)
	list, err := s.rincianRepo.FindByIDs(ctx, uniq)
	if err != nil {
		return nil, err
	}
	if len(list) != len(uniq) {
		return nil, apperror.NewBadRequest("rincian biaya tidak ditemukan")
	}
	meta := &kwitansiRincianMeta{}
	for i, r := range list {
		if r.Status != "disetujui" {
			return nil, apperror.NewBadRequest("semua rincian biaya wajib berstatus disetujui")
		}
		if r.KwitansiID != nil && (excludeKwitansiID == 0 || *r.KwitansiID != excludeKwitansiID) {
			return nil, apperror.NewBadRequest("rincian biaya sudah tertaut kwitansi lain")
		}
		sp, err := s.sppdRepo.FindByID(ctx, r.SPPDID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, apperror.NewBadRequest(fmt.Sprintf("SPPD #%d tidak ditemukan", r.SPPDID))
			}
			return nil, err
		}
		if i == 0 {
			meta.Tahun = sp.TahunSurat
			meta.KodeSub = strings.TrimSpace(sp.KodeSubKegiatan)
			meta.KodeRekening = strings.TrimSpace(sp.KodeRekening)
			meta.NamaSub = strings.TrimSpace(sp.NamaSubKegiatan)
			meta.FirstSPPD = sp
		} else {
			if sp.TahunSurat != meta.Tahun ||
				strings.TrimSpace(sp.KodeSubKegiatan) != meta.KodeSub ||
				strings.TrimSpace(sp.KodeRekening) != meta.KodeRekening {
				return nil, apperror.NewBadRequest("tahun anggaran, kode sub kegiatan, dan kode rekening rincian biaya harus sama")
			}
		}
		if r.TotalBiaya < 0 {
			return nil, apperror.NewBadRequest("total rincian biaya tidak valid")
		}
		if r.TotalBiaya > math.MaxInt64-meta.Total {
			return nil, apperror.NewBadRequest("total rincian biaya melebihi batas maksimum")
		}
		meta.Total += r.TotalBiaya
		meta.Rincians = append(meta.Rincians, r)
	}
	return meta, nil
}

func (s *kwitansiService) buildKwitansiEntity(
	ctx context.Context,
	req *dto.KwitansiRequest,
	existing *entity.Kwitansi,
	meta *kwitansiRincianMeta,
	actor SppdActor,
) (*entity.Kwitansi, []int64, error) {
	if req.TahunAnggaran < 1900 || req.TahunAnggaran > 2200 {
		return nil, nil, apperror.NewBadRequest("tahun anggaran harus antara 1900 dan 2200")
	}
	inst, _ := s.getInstansi(ctx)
	linked := meta != nil && len(meta.Rincians) > 0
	rincianIDs := []int64{}
	if linked {
		for _, r := range meta.Rincians {
			rincianIDs = append(rincianIDs, r.ID)
		}
	}
	tanggalBKU, err := parseOptionalDate(req.TanggalBKU)
	if err != nil {
		return nil, nil, err
	}
	tanggalKwitansi, err := parseOptionalDate(req.TanggalKwitansi)
	if err != nil {
		return nil, nil, err
	}
	tanggalLunas, err := parseOptionalDate(req.TanggalLunas)
	if err != nil {
		return nil, nil, err
	}
	jumlahUang := req.JumlahUang
	if linked {
		jumlahUang = meta.Total
	}
	if jumlahUang < 0 {
		return nil, nil, apperror.NewBadRequest("jumlah_uang minimal 0")
	}
	if req.PPN < 0 || req.PPh < 0 {
		return nil, nil, apperror.NewBadRequest("ppn dan pph minimal 0")
	}
	if req.PPN > jumlahUang {
		return nil, nil, apperror.NewBadRequest("ppn tidak boleh melebihi jumlah_uang")
	}
	if req.PPh > jumlahUang-req.PPN {
		return nil, nil, apperror.NewBadRequest("pph tidak boleh melebihi jumlah_uang - ppn")
	}
	sisa := jumlahUang - req.PPN
	jumlahDibayarkan := sisa - req.PPh

	k := &entity.Kwitansi{}
	if existing != nil {
		*k = *existing
	}
	k.TahunAnggaran = req.TahunAnggaran
	if linked {
		k.TahunAnggaran = meta.Tahun
	}
	k.KodeRekening = sppdString(req.KodeRekening, k.KodeRekening, "")
	if linked && strings.TrimSpace(req.KodeRekening) == "" {
		k.KodeRekening = meta.KodeRekening
	}
	k.KodeSubKegiatan = sppdString(req.KodeSubKegiatan, k.KodeSubKegiatan, "")
	if linked && strings.TrimSpace(req.KodeSubKegiatan) == "" {
		k.KodeSubKegiatan = meta.KodeSub
	}
	k.NamaSubKegiatan = sppdString(req.NamaSubKegiatan, k.NamaSubKegiatan, "")
	if linked && strings.TrimSpace(req.NamaSubKegiatan) == "" {
		k.NamaSubKegiatan = meta.NamaSub
	}
	k.NoBKU = strings.TrimSpace(req.NoBKU)
	k.TanggalBKU = tanggalBKU
	k.SudahTerimaDari = strings.TrimSpace(req.SudahTerimaDari)
	k.Keperluan = strings.TrimSpace(req.Keperluan)
	if linked && k.Keperluan == "" && meta.FirstSPPD != nil {
		k.Keperluan = strings.TrimSpace(meta.FirstSPPD.Perihal)
	}
	k.JumlahUang = jumlahUang
	k.PPN = req.PPN
	k.Sisa = sisa
	k.PPh = req.PPh
	k.JumlahDibayarkan = jumlahDibayarkan
	k.KotaKwitansi = sppdString(req.KotaKwitansi, k.KotaKwitansi, "")
	if k.KotaKwitansi == "" && inst != nil {
		k.KotaKwitansi = strings.TrimSpace(inst.Kota)
	}
	k.TanggalKwitansi = tanggalKwitansi
	k.TanggalLunas = tanggalLunas

	var firstR *entity.SppdRincianBiaya
	if linked {
		firstR = meta.Rincians[0]
	}
	// Snapshot bendahara.
	if req.BendaharaPegawaiID != nil {
		k.BendaharaPegawaiID = req.BendaharaPegawaiID
	} else if k.BendaharaPegawaiID == nil && firstR != nil {
		k.BendaharaPegawaiID = firstR.BendaharaPegawaiID
	} else if k.BendaharaPegawaiID == nil && inst != nil {
		k.BendaharaPegawaiID = inst.BendaharaPegawaiID
	}
	k.BendaharaNama = sppdString(req.BendaharaNama, k.BendaharaNama, "")
	if k.BendaharaNama == "" && firstR != nil {
		k.BendaharaNama = firstR.BendaharaNama
	}
	if k.BendaharaNama == "" && inst != nil {
		k.BendaharaNama = strings.TrimSpace(inst.BendaharaNama)
	}
	k.BendaharaNIP = sppdString(req.BendaharaNIP, k.BendaharaNIP, "")
	if k.BendaharaNIP == "" && firstR != nil {
		k.BendaharaNIP = firstR.BendaharaNIP
	}
	if k.BendaharaNIP == "" && inst != nil {
		k.BendaharaNIP = strings.TrimSpace(inst.BendaharaNIP)
	}

	// Snapshot penerima.
	if req.PenerimaPegawaiID != nil {
		k.PenerimaPegawaiID = req.PenerimaPegawaiID
	} else if k.PenerimaPegawaiID == nil && firstR != nil {
		k.PenerimaPegawaiID = firstR.PenerimaPegawaiID
	}
	k.PenerimaNama = sppdString(req.PenerimaNama, k.PenerimaNama, "")
	if k.PenerimaNama == "" && firstR != nil {
		k.PenerimaNama = firstR.PenerimaNama
	}
	k.PenerimaLabelIdentitas = sppdString(req.PenerimaLabelIdentitas, k.PenerimaLabelIdentitas, "NIP")
	if req.PenerimaLabelIdentitas == "" && k.PenerimaLabelIdentitas == "NIP" && firstR != nil {
		k.PenerimaLabelIdentitas = sppdString(firstR.PenerimaLabelIdentitas, "NIP", "NIP")
	}
	k.PenerimaNomorIdentitas = sppdString(req.PenerimaNomorIdentitas, k.PenerimaNomorIdentitas, "")
	if k.PenerimaNomorIdentitas == "" && firstR != nil {
		k.PenerimaNomorIdentitas = firstR.PenerimaNomorIdentitas
	}
	if req.PenerimaPangkatGolongan != nil {
		k.PenerimaPangkatGolongan = rapikanPangkatGolongan(*req.PenerimaPangkatGolongan)
	} else if k.PenerimaPangkatGolongan == nil && firstR != nil {
		k.PenerimaPangkatGolongan = firstR.PenerimaPangkatGolongan
	}

	// Snapshot PA.
	k.PALabel = sppdString(req.PALabel, k.PALabel, "")
	if firstR != nil {
		k.PALabel = sppdString(req.PALabel, firstR.PALabel, k.PALabel)
	}
	if inst != nil {
		k.PALabel = sppdString(k.PALabel, "", inst.PALabel)
	}
	if k.PALabel == "" {
		k.PALabel = "Pengguna Anggaran"
	}
	k.PANama = sppdString(req.PANama, k.PANama, "")
	if firstR != nil {
		k.PANama = sppdString(req.PANama, firstR.PANama, k.PANama)
	}
	if k.PANama == "" && inst != nil {
		k.PANama = strings.TrimSpace(inst.PejabatAtasNama)
	}
	if req.PAPangkatGolongan != nil {
		k.PAPangkatGolongan = rapikanPangkatGolongan(*req.PAPangkatGolongan)
	} else if k.PAPangkatGolongan == nil && firstR != nil {
		k.PAPangkatGolongan = firstR.PAPangkatGolongan
	}
	k.PANIP = sppdString(req.PANIP, k.PANIP, "")
	if firstR != nil {
		k.PANIP = sppdString(req.PANIP, firstR.PANIP, k.PANIP)
	}
	if k.PANIP == "" && inst != nil {
		k.PANIP = strings.TrimSpace(inst.PejabatAtasNIP)
	}

	// Snapshot PPTK.
	if req.PPTKPegawaiID != nil {
		k.PPTKPegawaiID = req.PPTKPegawaiID
	} else if k.PPTKPegawaiID == nil && inst != nil {
		k.PPTKPegawaiID = inst.PPTKPegawaiID
	}
	k.PPTKNama = sppdString(req.PPTKNama, k.PPTKNama, "")
	if k.PPTKNama == "" && inst != nil {
		k.PPTKNama = strings.TrimSpace(inst.PPTKNama)
	}
	k.PPTKNIP = sppdString(req.PPTKNIP, k.PPTKNIP, "")
	if k.PPTKNIP == "" && inst != nil {
		k.PPTKNIP = strings.TrimSpace(inst.PPTKNIP)
	}
	if req.TampilkanKotakParafPPK != nil {
		k.TampilkanKotakParafPPK = *req.TampilkanKotakParafPPK
	} else if existing == nil {
		k.TampilkanKotakParafPPK = true
	}

	if existing == nil {
		k.Status = "draft"
		k.CreatedBy = intPtrCopy(actor.UserID)
	}
	k.UpdatedBy = intPtrCopy(actor.UserID)
	return k, rincianIDs, nil
}

func (s *kwitansiService) List(ctx context.Context, filter repository.KwitansiFilter, page, limit int, actor SppdActor) (*dto.KwitansiListResponse, error) {
	if !actor.CanRead() {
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
	if st := strings.TrimSpace(filter.Status); st != "" {
		if st != "draft" && st != "verifikasi_ppk" && st != "disetujui_pa" && st != "lunas" && st != "batal" {
			return nil, apperror.NewBadRequest("status tidak valid")
		}
	}
	filter.Limit = limit
	filter.Offset = (page - 1) * limit
	list, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, mapKwitansiError(err)
	}
	data := make([]dto.KwitansiResponse, 0, len(list))
	for _, k := range list {
		data = append(data, *toKwitansiResponse(k))
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.KwitansiListResponse{
		Data:       data,
		Pagination: dto.Pagination{Page: page, Limit: limit, Total: total, TotalPages: totalPages},
	}, nil
}

func (s *kwitansiService) GetByID(ctx context.Context, id int64, actor SppdActor) (*dto.KwitansiResponse, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	k, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKwitansiError(err)
	}
	return toKwitansiResponse(k), nil
}

func (s *kwitansiService) Create(ctx context.Context, req *dto.KwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	var meta *kwitansiRincianMeta
	if len(req.RincianBiayaIDs) > 0 {
		var err error
		meta, err = s.validateRincianIDs(ctx, req.RincianBiayaIDs, 0)
		if err != nil {
			return nil, err
		}
	}
	k, rincianIDs, err := s.buildKwitansiEntity(ctx, req, nil, meta, actor)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, k, rincianIDs); err != nil {
		return nil, mapKwitansiError(err)
	}
	return s.GetByID(ctx, k.ID, actor)
}

func (s *kwitansiService) Update(ctx context.Context, id int64, req *dto.KwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKwitansiError(err)
	}
	if existing.Status == "batal" || existing.Status == "lunas" {
		return nil, apperror.NewConflict("kwitansi tidak dapat diubah pada status ini")
	}
	var meta *kwitansiRincianMeta
	if len(req.RincianBiayaIDs) > 0 || len(existing.RincianBiayaIDs) > 0 {
		ids := req.RincianBiayaIDs
		if req.RincianBiayaIDs == nil {
			ids = existing.RincianBiayaIDs
		}
		meta, err = s.validateRincianIDs(ctx, ids, id)
		if err != nil {
			return nil, err
		}
	}
	k, rincianIDs, err := s.buildKwitansiEntity(ctx, req, existing, meta, actor)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, k); err != nil {
		return nil, mapKwitansiError(err)
	}
	if req.RincianBiayaIDs != nil {
		if err := s.repo.SetRincian(ctx, id, rincianIDs); err != nil {
			return nil, mapKwitansiError(err)
		}
	}
	return s.GetByID(ctx, id, actor)
}

func (s *kwitansiService) SetRincian(ctx context.Context, id int64, req *dto.SetKwitansiRincianRequest, actor SppdActor) (*dto.KwitansiResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKwitansiError(err)
	}
	if existing.Status != "draft" {
		return nil, apperror.NewConflict("rincian biaya kwitansi hanya dapat diubah saat draft")
	}
	ids := []int64{}
	if req != nil {
		ids = req.RincianBiayaIDs
	}
	if len(ids) == 0 {
		if err := s.repo.SetRincian(ctx, id, []int64{}); err != nil {
			return nil, mapKwitansiError(err)
		}
		return s.GetByID(ctx, id, actor)
	}
	meta, err := s.validateRincianIDs(ctx, ids, id)
	if err != nil {
		return nil, err
	}
	if existing.PPN > meta.Total {
		return nil, apperror.NewBadRequest("ppn tidak boleh melebihi jumlah_uang")
	}
	if existing.PPh > meta.Total-existing.PPN {
		return nil, apperror.NewBadRequest("pph tidak boleh melebihi jumlah_uang - ppn")
	}
	existing.JumlahUang = meta.Total
	existing.Sisa = meta.Total - existing.PPN
	existing.JumlahDibayarkan = existing.Sisa - existing.PPh
	existing.KodeRekening = meta.KodeRekening
	existing.KodeSubKegiatan = meta.KodeSub
	existing.NamaSubKegiatan = meta.NamaSub
	existing.TahunAnggaran = meta.Tahun
	existing.UpdatedBy = intPtrCopy(actor.UserID)
	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, mapKwitansiError(err)
	}
	if err := s.repo.SetRincian(ctx, id, ids); err != nil {
		return nil, mapKwitansiError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *kwitansiService) transition(ctx context.Context, id int64, from, to string, actor SppdActor) (*dto.KwitansiResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	k, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKwitansiError(err)
	}
	if k.Status != from {
		return nil, apperror.NewConflict("status kwitansi tidak mengizinkan aksi ini")
	}
	if err := s.repo.UpdateStatus(ctx, id, to, actor.UserID); err != nil {
		return nil, mapKwitansiError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *kwitansiService) VerifikasiPPK(ctx context.Context, id int64, actor SppdActor) (*dto.KwitansiResponse, error) {
	return s.transition(ctx, id, "draft", "verifikasi_ppk", actor)
}

func (s *kwitansiService) SetujuiPA(ctx context.Context, id int64, actor SppdActor) (*dto.KwitansiResponse, error) {
	return s.transition(ctx, id, "verifikasi_ppk", "disetujui_pa", actor)
}

func (s *kwitansiService) Lunaskan(ctx context.Context, id int64, req *dto.LunaskanKwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	if req == nil {
		return nil, apperror.NewBadRequest("no_bku dan tanggal_bku wajib diisi")
	}
	noBKU := strings.TrimSpace(req.NoBKU)
	if noBKU == "" {
		return nil, apperror.NewBadRequest("no_bku wajib diisi")
	}
	tanggalBKU, err := parseTanggalWajib(req.TanggalBKU, "tanggal_bku")
	if err != nil {
		return nil, err
	}
	tanggalLunas := tanggalBKU
	if v := strings.TrimSpace(req.TanggalLunas); v != "" {
		tanggalLunas, err = parseTanggalWajib(v, "tanggal_lunas")
		if err != nil {
			return nil, err
		}
	}
	k, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKwitansiError(err)
	}
	if k.Status != "disetujui_pa" {
		return nil, apperror.NewConflict("hanya kwitansi disetujui PA yang dapat dilunaskan")
	}
	if err := s.repo.Lunaskan(ctx, id, noBKU, tanggalBKU, tanggalLunas, actor.UserID); err != nil {
		return nil, mapKwitansiError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *kwitansiService) Batal(ctx context.Context, id int64, req *dto.BatalKwitansiRequest, actor SppdActor) (*dto.KwitansiResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	alasan := ""
	if req != nil {
		alasan = strings.TrimSpace(req.AlasanBatal)
	}
	if alasan == "" {
		return nil, apperror.NewBadRequest("alasan_batal wajib diisi")
	}
	k, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKwitansiError(err)
	}
	if k.Status == "batal" {
		return nil, apperror.NewConflict("kwitansi sudah dibatalkan")
	}
	if k.Status == "lunas" {
		return nil, apperror.NewConflict("kwitansi yang sudah lunas tidak dapat dibatalkan")
	}
	if err := s.repo.Cancel(ctx, id, alasan, actor.UserID); err != nil {
		return nil, mapKwitansiError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *kwitansiService) Dokumen(ctx context.Context, id int64, format string, actor SppdActor) (*bytes.Buffer, string, error) {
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
	k, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, "", mapKwitansiError(err)
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, "", err
	}
	docx, err := dokumen.RenderKwitansi(k, inst)
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate kwitansi: %w", err)
	}
	base := fmt.Sprintf("kwitansi_%d", k.ID)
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

var _ = time.Now
