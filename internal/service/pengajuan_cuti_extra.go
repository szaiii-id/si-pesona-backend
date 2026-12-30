package service

import (
	"context"
	"fmt"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

func (s *pengajuanCutiService) hitungDurasiPengajuan(
	ctx context.Context,
	rule *cuti.Rule,
	mulai, selesai time.Time,
	reqLibur []dto.PengajuanCutiLiburRequest,
) ([]*entity.PengajuanCutiLibur, cuti.HasilDurasi, error) {
	liburDates := make(map[string]bool)
	liburList := make([]*entity.PengajuanCutiLibur, 0)

	if s.hariLiburRepo != nil {
		master, err := s.hariLiburRepo.FindByRentang(ctx, mulai, selesai)
		if err != nil {
			return nil, cuti.HasilDurasi{}, err
		}
		for _, h := range master {
			tgl := time.Date(h.Tanggal.Year(), h.Tanggal.Month(), h.Tanggal.Day(), 0, 0, 0, 0, time.UTC)
			liburList = append(liburList, &entity.PengajuanCutiLibur{
				Tanggal:    tgl,
				Keterangan: h.Nama,
			})
			liburDates[tgl.Format("2006-01-02")] = true
		}
	} else {
		// Fallback kompatibilitas untuk test/legacy tanpa master hari_libur.
		for _, l := range reqLibur {
			tgl, err := parseTanggal(l.Tanggal)
			if err != nil {
				continue
			}
			liburList = append(liburList, &entity.PengajuanCutiLibur{
				Tanggal:    tgl,
				Keterangan: l.Keterangan,
			})
			liburDates[tgl.Format("2006-01-02")] = true
		}
	}

	hasil, err := cuti.HitungDurasi(rule.SatuanDurasi, mulai, selesai, liburDates)
	if err != nil {
		return nil, cuti.HasilDurasi{}, apperror.NewBadRequest(err.Error())
	}
	return liburList, hasil, nil
}

func validateUploadsForRule(rule *cuti.Rule, uploads []dto.LampiranUpload) error {
	for _, u := range uploads {
		att := rule.AttachmentByKategori(u.Kategori)
		if att == nil {
			return apperror.NewBadRequest(fmt.Sprintf("lampiran kategori '%s' tidak berlaku untuk %s", u.Kategori, rule.Nama))
		}
		if _, _, _, _, err := validateLampiranUpload(u.Kategori, u.NamaAsli, u.Data); err != nil {
			return err
		}
	}
	return nil
}

func (s *pengajuanCutiService) validasiLampiranCreate(rule *cuti.Rule, uploads []dto.LampiranUpload) error {
	if err := validateUploadsForRule(rule, uploads); err != nil {
		return err
	}
	provided := make(map[string]bool, len(uploads))
	for _, u := range uploads {
		provided[u.Kategori] = true
	}
	for _, kat := range rule.RequiredAttachmentKategories() {
		if !provided[kat] {
			label := kat
			if att := rule.AttachmentByKategori(kat); att != nil {
				label = att.Label
			}
			return apperror.NewBadRequest(fmt.Sprintf("lampiran %s wajib diunggah", label))
		}
	}
	return nil
}

func (s *pengajuanCutiService) validasiLampiranUpdate(
	ctx context.Context,
	pengajuanID int,
	rule *cuti.Rule,
	uploads []dto.LampiranUpload,
) error {
	if err := validateUploadsForRule(rule, uploads); err != nil {
		return err
	}
	provided := make(map[string]bool, len(uploads))
	for _, u := range uploads {
		provided[u.Kategori] = true
	}
	if s.lampiranRepo != nil {
		existing, err := s.lampiranRepo.FindByPengajuanID(ctx, pengajuanID)
		if err != nil {
			return err
		}
		for _, l := range existing {
			provided[l.Kategori] = true
		}
	}
	for _, kat := range rule.RequiredAttachmentKategories() {
		if !provided[kat] {
			label := kat
			if att := rule.AttachmentByKategori(kat); att != nil {
				label = att.Label
			}
			return apperror.NewBadRequest(fmt.Sprintf("lampiran %s wajib diunggah", label))
		}
	}
	return nil
}

func (s *pengajuanCutiService) simpanLampiranPengajuan(
	ctx context.Context,
	pengajuanID int,
	uploads []dto.LampiranUpload,
	createdBy int,
) error {
	if len(uploads) == 0 {
		return nil
	}
	if s.lampiranRepo == nil {
		return apperror.ErrServiceUnavailable
	}
	saved := make([]*entity.PengajuanCutiLampiran, 0, len(uploads))
	cleanup := func() {
		for _, l := range saved {
			_ = s.lampiranRepo.Delete(ctx, l.ID)
			hapusFileLampiran(s.uploadDir, l.Path)
		}
	}
	for _, u := range uploads {
		kategori, nama, mime, ext, err := validateLampiranUpload(u.Kategori, u.NamaAsli, u.Data)
		if err != nil {
			cleanup()
			return err
		}
		relPath, err := simpanFileLampiran(s.uploadDir, pengajuanID, ext, u.Data)
		if err != nil {
			cleanup()
			return err
		}
		var createdPtr *int
		if createdBy > 0 {
			created := createdBy
			createdPtr = &created
		}
		l := &entity.PengajuanCutiLampiran{
			PengajuanCutiID: pengajuanID,
			Kategori:        kategori,
			NamaAsli:        nama,
			Path:            relPath,
			MimeType:        mime,
			Ukuran:          int64(len(u.Data)),
			CreatedBy:       createdPtr,
		}
		if err := s.lampiranRepo.Create(ctx, l); err != nil {
			hapusFileLampiran(s.uploadDir, relPath)
			cleanup()
			return err
		}
		saved = append(saved, l)
	}
	return nil
}

func (s *pengajuanCutiService) lampiranResponses(ctx context.Context, pengajuanID int) []dto.LampiranCutiResponse {
	out := make([]dto.LampiranCutiResponse, 0)
	if s.lampiranRepo == nil {
		return out
	}
	list, err := s.lampiranRepo.FindByPengajuanID(ctx, pengajuanID)
	if err != nil {
		return out
	}
	for _, l := range list {
		out = append(out, dto.LampiranCutiResponse{
			ID:              l.ID,
			PengajuanCutiID: l.PengajuanCutiID,
			Kategori:        l.Kategori,
			NamaAsli:        l.NamaAsli,
			MimeType:        l.MimeType,
			Ukuran:          l.Ukuran,
			CreatedAt:       l.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return out
}

func effectiveDurasiSnapshot(p *entity.PengajuanCuti) (int, string, string) {
	nilai := p.DurasiNilai
	satuan := p.SatuanDurasi
	if satuan == "" {
		satuan = string(cuti.SatuanHariKerja)
	}
	if nilai <= 0 {
		nilai = p.JumlahHariKerja
	}
	return nilai, satuan, cuti.FormatDurasiLabel(nilai, cuti.ParseSatuanDurasi(satuan))
}
