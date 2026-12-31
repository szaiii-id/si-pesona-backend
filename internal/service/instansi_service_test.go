package service_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeInstansiRepo struct {
	data *entity.PengaturanInstansi
}

func (f *fakeInstansiRepo) Get(ctx context.Context) (*entity.PengaturanInstansi, error) {
	if f.data == nil {
		return nil, errors.New("not found")
	}
	copyVal := *f.data
	return &copyVal, nil
}

func (f *fakeInstansiRepo) Update(ctx context.Context, i *entity.PengaturanInstansi, updatedBy int) error {
	copyVal := *i
	f.data = &copyVal
	return nil
}

func (f *fakeInstansiRepo) UpdateLogo(ctx context.Context, logoPath, logoMime string, updatedBy int) error {
	f.data.LogoPath = logoPath
	f.data.LogoMime = logoMime
	return nil
}

func (f *fakeInstansiRepo) DeleteLogo(ctx context.Context, updatedBy int) error {
	f.data.LogoPath = ""
	f.data.LogoMime = ""
	return nil
}

func makePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	img.Set(10, 10, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestInstansiService_UpdateAndLogo(t *testing.T) {
	ctx := context.Background()
	repo := &fakeInstansiRepo{data: &entity.PengaturanInstansi{ID: 1, Dinas: "LAMA", Kota: "Kota"}}
	dir := t.TempDir()
	svc := service.NewInstansiService(repo, dir)

	t.Run("Update teks instansi", func(t *testing.T) {
		res, err := svc.Update(ctx, &dto.UpdateInstansiRequest{
			Pemprov: " PEMERINTAH ", Dinas: " DINAS BARU ", Alamat: "Alamat", Kota: "Kota",
			KodeKlasifikasiSurat: "800", KodeInstansiSurat: "Dispar",
			PejabatAtasJabatan: " Gubernur Kalimantan Selatan ",
			PejabatAtasNama:    " Gubernur Kalsel ",
			PejabatAtasNIP:     " 196000000000000001 ",
			FormulirKepada:     " Yth. BUPATI CONTOH ",
			FormulirCq:         " Cq. Kepala BKPSDM ",
			FormulirKotaTujuan: " Contoh ",
		}, 1)
		require.NoError(t, err)
		assert.Equal(t, "DINAS BARU", res.Dinas)
		assert.Equal(t, "PEMERINTAH", res.Pemprov)
		assert.Equal(t, "DISPAR", res.KodeInstansiSurat)
		assert.Equal(t, "Gubernur Kalimantan Selatan", res.PejabatAtasJabatan)
		assert.Equal(t, "Gubernur Kalsel", res.PejabatAtasNama)
		assert.Equal(t, "196000000000000001", res.PejabatAtasNIP)
		assert.Equal(t, "Yth. BUPATI CONTOH", res.FormulirKepada)
		assert.Equal(t, "Cq. Kepala BKPSDM", res.FormulirCq)
		assert.Equal(t, "Contoh", res.FormulirKotaTujuan)
	})

	t.Run("Upload logo PNG lalu baca dan hapus", func(t *testing.T) {
		logo := makePNG(t)
		res, err := svc.UploadLogo(ctx, bytes.NewReader(logo), 1)
		require.NoError(t, err)
		assert.True(t, res.HasLogo)
		assert.Equal(t, "image/png", repo.data.LogoMime)
		assert.NotEmpty(t, repo.data.LogoPath)

		got, err := svc.ReadLogo(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, got)
		_, err = os.Stat(filepath.Join(dir, "instansi", repo.data.LogoPath))
		require.NoError(t, err)

		res, err = svc.DeleteLogo(ctx, 1)
		require.NoError(t, err)
		assert.False(t, res.HasLogo)
		assert.False(t, res.IsDefaultLogo)
		logoAfterDelete, err := svc.ReadLogo(ctx)
		require.Error(t, err)
		assert.Empty(t, logoAfterDelete)
	})

	t.Run("Logo kosong tidak fallback ke aset Kalsel", func(t *testing.T) {
		svcDefault := service.NewInstansiService(&fakeInstansiRepo{data: &entity.PengaturanInstansi{ID: 1}}, dir)
		res, err := svcDefault.Get(ctx)
		require.NoError(t, err)
		assert.False(t, res.HasLogo)
		assert.False(t, res.IsDefaultLogo)
		logo, err := svcDefault.ReadLogo(ctx)
		require.Error(t, err)
		assert.Empty(t, logo)
	})

	t.Run("Logo default-kalsel.png tetap dikenali untuk data demo", func(t *testing.T) {
		svcDefault := service.NewInstansiService(&fakeInstansiRepo{data: &entity.PengaturanInstansi{ID: 1, LogoPath: service.DefaultLogoName}}, dir)
		res, err := svcDefault.Get(ctx)
		require.NoError(t, err)
		assert.True(t, res.HasLogo)
		assert.True(t, res.IsDefaultLogo)
		logo, err := svcDefault.ReadLogo(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, logo)
	})

	t.Run("Tolak file bukan gambar", func(t *testing.T) {
		_, err := svc.UploadLogo(ctx, strings.NewReader("bukan gambar"), 1)
		require.Error(t, err)
	})
}
