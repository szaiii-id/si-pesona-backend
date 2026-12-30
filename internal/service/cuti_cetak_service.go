package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/cuti"
)

type CutiCetakService interface {
	CetakSurat(ctx context.Context, id int) (*bytes.Buffer, string, error)
	CetakFormulir(ctx context.Context, id int) (*bytes.Buffer, string, error)
	CetakSuratPDF(ctx context.Context, id int) (*bytes.Buffer, string, error)
	CetakFormulirPDF(ctx context.Context, id int) (*bytes.Buffer, string, error)
}

type cutiCetakService struct {
	pengajuanRepo repository.PengajuanCutiRepository
	pegawaiRepo   repository.PegawaiRepository
	jenisCutiRepo repository.JenisCutiRepository
	kuotaRepo     repository.KuotaCutiRepository
	instansi      InstansiProvider
	converter     converter.Converter
}

type CutiCetakOption func(*cutiCetakService)

func WithConverter(c converter.Converter) CutiCetakOption {
	return func(s *cutiCetakService) { s.converter = c }
}

func NewCutiCetakService(
	pengajuanRepo repository.PengajuanCutiRepository,
	pegawaiRepo repository.PegawaiRepository,
	jenisCutiRepo repository.JenisCutiRepository,
	kuotaRepo repository.KuotaCutiRepository,
	instansi InstansiProvider,
	opts ...CutiCetakOption,
) CutiCetakService {
	s := &cutiCetakService{
		pengajuanRepo: pengajuanRepo,
		pegawaiRepo:   pegawaiRepo,
		jenisCutiRepo: jenisCutiRepo,
		kuotaRepo:     kuotaRepo,
		instansi:      instansi,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *cutiCetakService) CetakSurat(ctx context.Context, id int) (*bytes.Buffer, string, error) {
	data, err := s.fetchData(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if s.instansi == nil {
		return nil, "", apperror.ErrServiceUnavailable
	}
	instansi, err := s.instansi.GetEntity(ctx)
	if err != nil {
		return nil, "", err
	}
	var logo []byte
	if logoData, err := s.instansi.ReadLogo(ctx); err == nil {
		logo = logoData
	} else if !errors.Is(err, apperror.ErrNotFound) {
		slog.Warn("gagal membaca logo instansi untuk cetak surat", "pengajuan_id", id, "error", err)
	}

	docxBytes, err := dokumen.RenderSurat(data, instansi, logo)
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate surat: %w", err)
	}
	filename := fmt.Sprintf("surat_izin_cuti_%s.docx", s.namaFilePegawai(data.Pegawai))
	return bytes.NewBuffer(docxBytes), filename, nil
}

func (s *cutiCetakService) CetakFormulir(ctx context.Context, id int) (*bytes.Buffer, string, error) {
	data, err := s.fetchData(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if s.instansi == nil {
		return nil, "", apperror.ErrServiceUnavailable
	}
	instansi, err := s.instansi.GetEntity(ctx)
	if err != nil {
		return nil, "", err
	}
	docxBytes, err := dokumen.RenderFormulir(data, instansi)
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate formulir: %w", err)
	}
	filename := fmt.Sprintf("formulir_permintaan_cuti_%s.docx", s.namaFilePegawai(data.Pegawai))
	return bytes.NewBuffer(docxBytes), filename, nil
}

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

func (s *cutiCetakService) fetchData(ctx context.Context, id int) (*dokumen.Data, error) {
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

	tahun := pengajuan.TanggalMulai.Year()
	kuota, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, pengajuan.PegawaiID, pengajuan.JenisCutiID, tahun)

	data := &dokumen.Data{
		Pengajuan:   pengajuan,
		Pegawai:     pegawai,
		JenisCuti:   jenisCuti,
		Kuota:       kuota,
		NamaLengkap: s.formatNamaLengkap(pegawai),
	}

	if list, err := s.jenisCutiRepo.FindAll(ctx); err == nil {
		for _, j := range list {
			if j.IsActive {
				data.JenisCutiList = append(data.JenisCutiList, j)
			}
		}
		found := false
		for _, j := range data.JenisCutiList {
			if j.ID == jenisCuti.ID {
				found = true
				break
			}
		}
		if !found {
			data.JenisCutiList = append(data.JenisCutiList, jenisCuti)
		}
		sort.SliceStable(data.JenisCutiList, func(i, j int) bool {
			return data.JenisCutiList[i].ID < data.JenisCutiList[j].ID
		})
	}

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

func (s *cutiCetakService) fetchPejabat(ctx context.Context, data *dokumen.Data, pegawaiLengkap *entity.PegawaiLengkap) error {
	if pegawaiLengkap == nil {
		return errors.New("data pegawai lengkap tidak tersedia")
	}

	selfID, parentID, rootID, err := s.pegawaiRepo.FindSatkerHierarchy(ctx, int64(pegawaiLengkap.SatuanKerjaID))
	if err != nil {
		return fmt.Errorf("gagal fetch hierarki satker: %w", err)
	}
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

	if atasan1, err := s.pegawaiRepo.FindPejabatByEselon(ctx, selfID, 3, data.Pegawai.ID); err == nil && atasan1 != nil {
		data.NamaAtasan1 = strings.ToUpper(atasan1.Nama)
		data.NIPAtasan1 = atasan1.NIP
		if lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, atasan1.ID); err == nil && lengkap != nil {
			data.JabatanAtasan1 = strings.ToUpper(lengkap.JabatanNama)
		}
	}
	if parentID > 0 {
		if atasan2, err := s.pegawaiRepo.FindPejabatByEselon(ctx, parentID, 2, 0); err == nil && atasan2 != nil {
			data.NamaAtasan2 = strings.ToUpper(atasan2.Nama)
			data.NIPAtasan2 = atasan2.NIP
			if lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, atasan2.ID); err == nil && lengkap != nil {
				data.JabatanAtasan2 = strings.ToUpper(lengkap.JabatanNama)
			}
		}
	}
	if rootID > 0 {
		if kadis, err := s.pegawaiRepo.FindPejabatByEselon(ctx, rootID, 1, 0); err == nil && kadis != nil {
			data.NamaKadis = strings.ToUpper(kadis.Nama)
			data.NIPKadis = kadis.NIP
			if lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, kadis.ID); err == nil && lengkap != nil {
				data.PangkatKadis = lengkap.GolonganPangkat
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

func (s *cutiCetakService) namaFilePegawai(p *entity.Pegawai) string {
	name := strings.TrimSpace(p.NamaPanggilan)
	if name == "" {
		name = p.Nama
	}
	return s.sanitizeFilename(name)
}

func (s *cutiCetakService) sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "", ",", "", ".", "", "'", "",
	)
	cleaned := strings.ToLower(replacer.Replace(strings.TrimSpace(name)))
	return strings.Join(strings.Fields(cleaned), "_")
}
