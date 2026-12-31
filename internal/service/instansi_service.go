package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "image/jpeg"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/assets"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

const (
	maxLogoBytes     = 2 << 20 // 2 MB
	maxLogoDimension = 3000
	DefaultLogoName  = "default-kalsel.png"
)

type InstansiProvider interface {
	GetEntity(ctx context.Context) (*entity.PengaturanInstansi, error)
	ReadLogo(ctx context.Context) ([]byte, error)
}

type InstansiService interface {
	InstansiProvider
	Get(ctx context.Context) (*dto.InstansiResponse, error)
	Update(ctx context.Context, req *dto.UpdateInstansiRequest, updatedBy int) (*dto.InstansiResponse, error)
	UploadLogo(ctx context.Context, r io.Reader, updatedBy int) (*dto.InstansiResponse, error)
	DeleteLogo(ctx context.Context, updatedBy int) (*dto.InstansiResponse, error)
}

type instansiService struct {
	repo      repository.InstansiRepository
	uploadDir string
}

func NewInstansiService(repo repository.InstansiRepository, uploadDir string) InstansiService {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	return &instansiService{repo: repo, uploadDir: uploadDir}
}

func (s *instansiService) logoDir() string {
	return filepath.Join(s.uploadDir, "instansi")
}

func firstNonEmpty(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func (s *instansiService) toResponse(i *entity.PengaturanInstansi) *dto.InstansiResponse {
	return &dto.InstansiResponse{
		ID:                      i.ID,
		Pemprov:                 i.Pemprov,
		Dinas:                   i.Dinas,
		Alamat:                  i.Alamat,
		Telepon:                 i.Telepon,
		Website:                 i.Website,
		Email:                   i.Email,
		Kota:                    i.Kota,
		KodeKlasifikasiSurat:    i.KodeKlasifikasiSurat,
		KodeInstansiSurat:       i.KodeInstansiSurat,
		PejabatAtasJabatan:      i.PejabatAtasJabatan,
		PejabatAtasNama:         i.PejabatAtasNama,
		PejabatAtasNIP:          i.PejabatAtasNIP,
		FormulirKepada:          i.FormulirKepada,
		FormulirCq:              i.FormulirCq,
		FormulirKotaTujuan:      i.FormulirKotaTujuan,
		KodeKlasifikasiSPT:      i.KodeKlasifikasiSPT,
		SPTNomorAwal:            i.SPTNomorAwal,
		SPTDitetapkanDi:         i.SPTDitetapkanDi,
		SPTPenandatanganLabel:   i.SPTPenandatanganLabel,
		SPTPenandatanganNama:    i.SPTPenandatanganNama,
		SPTPenandatanganPangkat: i.SPTPenandatanganPangkat,
		SPTPenandatanganNIP:     i.SPTPenandatanganNIP,
		JudulSPPD:               i.JudulSPPD,
		TampilkanPangkatPASPPD:  i.TampilkanPangkatPASPPD,
		TeksPerhatianSPPD:       i.TeksPerhatianSPPD,
		PALabel:                 i.PALabel,
		PPKLabel:                i.PPKLabel,
		BendaharaPegawaiID:      i.BendaharaPegawaiID,
		BendaharaNama:           i.BendaharaNama,
		BendaharaNIP:            i.BendaharaNIP,
		PPTKPegawaiID:           i.PPTKPegawaiID,
		PPTKNama:                i.PPTKNama,
		PPTKNIP:                 i.PPTKNIP,
		HasLogo:                 i.LogoPath != "",
		IsDefaultLogo:           i.LogoPath == DefaultLogoName,
		LogoUpdatedAt:           i.LogoUpdatedAt,
		UpdatedAt:               i.UpdatedAt,
	}
}

func mapInstansiError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}
	return err
}

func (s *instansiService) GetEntity(ctx context.Context) (*entity.PengaturanInstansi, error) {
	i, err := s.repo.Get(ctx)
	if err != nil {
		return nil, mapInstansiError(err)
	}
	return i, nil
}

func (s *instansiService) Get(ctx context.Context) (*dto.InstansiResponse, error) {
	i, err := s.GetEntity(ctx)
	if err != nil {
		return nil, err
	}
	return s.toResponse(i), nil
}

func (s *instansiService) Update(ctx context.Context, req *dto.UpdateInstansiRequest, updatedBy int) (*dto.InstansiResponse, error) {
	i, err := s.GetEntity(ctx)
	if err != nil {
		return nil, err
	}
	i.Pemprov = strings.TrimSpace(req.Pemprov)
	i.Dinas = strings.TrimSpace(req.Dinas)
	i.Alamat = strings.TrimSpace(req.Alamat)
	i.Telepon = strings.TrimSpace(req.Telepon)
	i.Website = strings.TrimSpace(req.Website)
	i.Email = strings.TrimSpace(req.Email)
	i.Kota = strings.TrimSpace(req.Kota)
	i.KodeKlasifikasiSurat = strings.TrimSpace(req.KodeKlasifikasiSurat)
	i.KodeInstansiSurat = strings.ToUpper(strings.TrimSpace(req.KodeInstansiSurat))
	i.PejabatAtasJabatan = strings.TrimSpace(req.PejabatAtasJabatan)
	i.PejabatAtasNama = strings.TrimSpace(req.PejabatAtasNama)
	i.PejabatAtasNIP = strings.TrimSpace(req.PejabatAtasNIP)
	i.FormulirKepada = strings.TrimSpace(req.FormulirKepada)
	i.FormulirCq = strings.TrimSpace(req.FormulirCq)
	i.FormulirKotaTujuan = strings.TrimSpace(req.FormulirKotaTujuan)
	if req.SPTNomorAwal != nil && *req.SPTNomorAwal < 1 {
		return nil, apperror.NewBadRequest("nomor urut awal SPT minimal 1")
	}
	i.KodeKlasifikasiSPT = strings.TrimSpace(req.KodeKlasifikasiSPT)
	i.SPTNomorAwal = req.SPTNomorAwal
	i.SPTDitetapkanDi = strings.TrimSpace(req.SPTDitetapkanDi)
	i.SPTPenandatanganLabel = strings.TrimSpace(req.SPTPenandatanganLabel)
	i.SPTPenandatanganNama = strings.TrimSpace(req.SPTPenandatanganNama)
	i.SPTPenandatanganPangkat = strings.TrimSpace(req.SPTPenandatanganPangkat)
	i.SPTPenandatanganNIP = strings.TrimSpace(req.SPTPenandatanganNIP)
	judulSPPD := strings.TrimSpace(req.JudulSPPD)
	if judulSPPD == "" {
		judulSPPD = "SPD"
	}
	i.JudulSPPD = judulSPPD
	i.TampilkanPangkatPASPPD = req.TampilkanPangkatPASPPD
	i.TeksPerhatianSPPD = strings.TrimSpace(req.TeksPerhatianSPPD)
	i.PALabel = firstNonEmpty(strings.TrimSpace(req.PALabel), "Pengguna Anggaran")
	i.PPKLabel = firstNonEmpty(strings.TrimSpace(req.PPKLabel), "PPK-SKPD")
	i.BendaharaPegawaiID = req.BendaharaPegawaiID
	i.BendaharaNama = strings.TrimSpace(req.BendaharaNama)
	i.BendaharaNIP = strings.TrimSpace(req.BendaharaNIP)
	i.PPTKPegawaiID = req.PPTKPegawaiID
	i.PPTKNama = strings.TrimSpace(req.PPTKNama)
	i.PPTKNIP = strings.TrimSpace(req.PPTKNIP)

	if err := s.repo.Update(ctx, i, updatedBy); err != nil {
		return nil, mapInstansiError(err)
	}
	return s.Get(ctx)
}

func (s *instansiService) UploadLogo(ctx context.Context, r io.Reader, updatedBy int) (*dto.InstansiResponse, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxLogoBytes+1))
	if err != nil {
		return nil, apperror.NewBadRequest("gagal membaca file logo")
	}
	if len(data) == 0 {
		return nil, apperror.NewBadRequest("file logo kosong")
	}
	if len(data) > maxLogoBytes {
		return nil, apperror.NewBadRequest("ukuran logo maksimal 2 MB")
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") {
		return nil, apperror.NewBadRequest("logo harus berupa gambar PNG atau JPG yang valid")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxLogoDimension || cfg.Height > maxLogoDimension {
		return nil, apperror.NewBadRequest(fmt.Sprintf("dimensi logo maksimal %dx%d piksel", maxLogoDimension, maxLogoDimension))
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, apperror.NewBadRequest("gambar logo tidak dapat dibaca")
	}
	var pngBuf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(&pngBuf, img); err != nil {
		return nil, fmt.Errorf("gagal memproses logo: %w", err)
	}

	dir := s.logoDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("gagal menyiapkan folder logo: %w", err)
	}
	suffix, err := randomHex(8)
	if err != nil {
		return nil, err
	}
	filename := fmt.Sprintf("logo-%s.png", suffix)
	finalPath := filepath.Join(dir, filename)

	tmp, err := os.CreateTemp(dir, "logo-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("gagal membuat file logo: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(pngBuf.Bytes()); err != nil {
		_ = tmp.Close()
		return nil, fmt.Errorf("gagal menulis logo: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return nil, fmt.Errorf("gagal menutup file logo: %w", err)
	}
	if err := os.Rename(tmpName, finalPath); err != nil {
		return nil, fmt.Errorf("gagal menyimpan logo: %w", err)
	}
	cleanup = false

	current, err := s.GetEntity(ctx)
	if err != nil {
		_ = os.Remove(finalPath)
		return nil, err
	}
	if err := s.repo.UpdateLogo(ctx, filename, "image/png", updatedBy); err != nil {
		_ = os.Remove(finalPath)
		return nil, mapInstansiError(err)
	}
	if current.LogoPath != "" && current.LogoPath != DefaultLogoName && current.LogoPath != filename {
		_ = os.Remove(filepath.Join(dir, filepath.Base(current.LogoPath)))
	}
	return s.Get(ctx)
}

func (s *instansiService) DeleteLogo(ctx context.Context, updatedBy int) (*dto.InstansiResponse, error) {
	current, err := s.GetEntity(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.repo.DeleteLogo(ctx, updatedBy); err != nil {
		return nil, mapInstansiError(err)
	}
	if current.LogoPath != "" && current.LogoPath != DefaultLogoName {
		_ = os.Remove(filepath.Join(s.logoDir(), filepath.Base(current.LogoPath)))
	}
	return s.Get(ctx)
}

func (s *instansiService) ReadLogo(ctx context.Context) ([]byte, error) {
	i, err := s.GetEntity(ctx)
	if err != nil {
		return nil, err
	}
	if i.LogoPath == "" {
		return nil, apperror.ErrNotFound
	}
	if i.LogoPath == DefaultLogoName {
		return assets.LogoKalsel, nil
	}
	data, err := os.ReadFile(filepath.Join(s.logoDir(), filepath.Base(i.LogoPath)))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return data, nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
