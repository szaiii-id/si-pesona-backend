package service

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

type fakeInformasiRepo struct {
	items      map[int64]*entity.Informasi
	nextID     int64
	nextLampID int64
}

func newFakeInformasiRepo() *fakeInformasiRepo {
	return &fakeInformasiRepo{items: map[int64]*entity.Informasi{}, nextID: 1, nextLampID: 1}
}

func (f *fakeInformasiRepo) Create(_ context.Context, info *entity.Informasi) error {
	info.ID = f.nextID
	f.nextID++
	cp := *info
	cp.Lampiran = nil
	f.items[info.ID] = &cp
	return nil
}

func (f *fakeInformasiRepo) Update(_ context.Context, info *entity.Informasi) error {
	existing, ok := f.items[info.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	existing.Kategori = info.Kategori
	existing.Judul = info.Judul
	existing.Deskripsi = info.Deskripsi
	existing.Catatan = info.Catatan
	existing.UpdatedBy = info.UpdatedBy
	return nil
}

func (f *fakeInformasiRepo) SoftDelete(_ context.Context, id int64, _ int) error {
	if _, ok := f.items[id]; !ok {
		return pgx.ErrNoRows
	}
	delete(f.items, id)
	return nil
}

func (f *fakeInformasiRepo) FindByID(_ context.Context, id int64) (*entity.Informasi, error) {
	info, ok := f.items[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	cp := *info
	cp.Lampiran = append([]*entity.LampiranInformasi(nil), info.Lampiran...)
	return &cp, nil
}

func (f *fakeInformasiRepo) FindAll(_ context.Context, filter repository.InformasiFilter) ([]*entity.Informasi, int, error) {
	out := make([]*entity.Informasi, 0)
	for _, info := range f.items {
		if filter.Kategori != "" && info.Kategori != filter.Kategori {
			continue
		}
		out = append(out, info)
	}
	total := len(out)
	if filter.Offset >= len(out) {
		return []*entity.Informasi{}, total, nil
	}
	end := filter.Offset + filter.Limit
	if end > len(out) {
		end = len(out)
	}
	return out[filter.Offset:end], total, nil
}

func (f *fakeInformasiRepo) FindLampiranByInformasiID(_ context.Context, informasiID int64) ([]*entity.LampiranInformasi, error) {
	if info, ok := f.items[informasiID]; ok {
		return info.Lampiran, nil
	}
	return []*entity.LampiranInformasi{}, nil
}

func (f *fakeInformasiRepo) FindLampiranByInformasiIDs(_ context.Context, ids []int64) (map[int64][]*entity.LampiranInformasi, error) {
	out := map[int64][]*entity.LampiranInformasi{}
	for _, id := range ids {
		if info, ok := f.items[id]; ok {
			out[id] = info.Lampiran
		}
	}
	return out, nil
}

func (f *fakeInformasiRepo) CreateLampiranBatch(_ context.Context, items []*entity.LampiranInformasi) error {
	for _, l := range items {
		l.ID = f.nextLampID
		f.nextLampID++
		if info, ok := f.items[l.InformasiID]; ok {
			info.Lampiran = append(info.Lampiran, l)
		}
	}
	return nil
}

func (f *fakeInformasiRepo) FindLampiranByID(_ context.Context, informasiID, id int64) (*entity.LampiranInformasi, error) {
	if info, ok := f.items[informasiID]; ok {
		for _, l := range info.Lampiran {
			if l.ID == id {
				return l, nil
			}
		}
	}
	return nil, pgx.ErrNoRows
}

func (f *fakeInformasiRepo) DeleteLampiran(ctx context.Context, id int64) error {
	for _, info := range f.items {
		for i, l := range info.Lampiran {
			if l.ID == id {
				info.Lampiran = append(info.Lampiran[:i], info.Lampiran[i+1:]...)
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func makeDocxBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	require.NoError(t, err)
	_, err = w.Write([]byte("<w:document/>"))
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestInformasiService_ValidationAndCRUD(t *testing.T) {
	repo := newFakeInformasiRepo()
	svc := NewInformasiService(repo, t.TempDir())
	ctx := context.Background()

	_, err := svc.Create(ctx, &dto.CreateInformasiRequest{Kategori: "lain", Judul: "Judul", Deskripsi: ""}, 1)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)
	_, err = svc.Create(ctx, &dto.CreateInformasiRequest{Kategori: "pengumuman", Judul: "AB", Deskripsi: ""}, 1)
	require.Error(t, err)
	_, err = svc.Create(ctx, &dto.CreateInformasiRequest{Kategori: "pengumuman", Judul: "Judul Valid", Deskripsi: string(make([]byte, 5001))}, 1)
	require.Error(t, err)

	created, err := svc.Create(ctx, &dto.CreateInformasiRequest{
		Kategori: "PENGUMUMAN", Judul: "  Rapat Bulanan  ", Deskripsi: " Isi rapat ", Catatan: " Bawa dokumen ",
	}, 7)
	require.NoError(t, err)
	require.Equal(t, int64(1), created.ID)
	require.Equal(t, "pengumuman", created.Kategori)
	require.Equal(t, "Rapat Bulanan", created.Judul)
	require.Equal(t, "Isi rapat", created.Deskripsi)
	require.Equal(t, "Bawa dokumen", created.Catatan)

	updated, err := svc.Update(ctx, created.ID, &dto.UpdateInformasiRequest{
		Kategori: "perpustakaan", Judul: "Panduan Baru", Deskripsi: "Dokumen", Catatan: "",
	}, 8)
	require.NoError(t, err)
	require.Equal(t, "perpustakaan", updated.Kategori)
	require.Equal(t, "Panduan Baru", updated.Judul)

	list, err := svc.List(ctx, repository.InformasiFilter{Kategori: "perpustakaan"}, 1, 20)
	require.NoError(t, err)
	require.Equal(t, 1, list.Pagination.Total)
	require.Len(t, list.Data, 1)

	require.NoError(t, svc.Delete(ctx, created.ID, 9))
	_, err = svc.GetByID(ctx, created.ID)
	require.ErrorIs(t, err, apperror.ErrNotFound)
}

func TestInformasiService_UploadValidationStorageDownloadDelete(t *testing.T) {
	repo := newFakeInformasiRepo()
	uploadDir := t.TempDir()
	svc := NewInformasiService(repo, uploadDir)
	ctx := context.Background()
	info, err := svc.Create(ctx, &dto.CreateInformasiRequest{Kategori: "perpustakaan", Judul: "Dokumen Uji"}, 1)
	require.NoError(t, err)

	pdf := []byte("%PDF-1.4\ncontoh dokumen\n")
	docx := makeDocxBytes(t)
	res, err := svc.UploadLampiran(ctx, info.ID, []dto.InformasiLampiranInput{
		{NamaAsli: "panduan.pdf", Data: pdf},
		{NamaAsli: "lampiran.docx", Data: docx},
	}, 2)
	require.NoError(t, err)
	require.Len(t, res, 2)
	require.Equal(t, "application/pdf", res[0].MimeType)
	require.Contains(t, res[1].MimeType, "wordprocessingml")

	// File tersimpan di UPLOAD_DIR/informasi/<id>/ dan path aman.
	entries, err := os.ReadDir(filepath.Join(uploadDir, "informasi", "1"))
	require.NoError(t, err)
	require.Len(t, entries, 2)

	// Validasi format.
	_, err = svc.UploadLampiran(ctx, info.ID, []dto.InformasiLampiranInput{{NamaAsli: "evil.exe", Data: []byte("MZ")}}, 2)
	require.Error(t, err)
	_, err = svc.UploadLampiran(ctx, info.ID, []dto.InformasiLampiranInput{{NamaAsli: "palsu.pdf", Data: []byte("bukan pdf")}}, 2)
	require.Error(t, err)
	_, err = svc.UploadLampiran(ctx, info.ID, []dto.InformasiLampiranInput{{NamaAsli: "kosong.pdf", Data: nil}}, 2)
	require.Error(t, err)
	_, err = svc.UploadLampiran(ctx, info.ID, []dto.InformasiLampiranInput{{NamaAsli: "besar.pdf", Data: append([]byte("%PDF-1.4\n"), make([]byte, MaxInformasiLampiranSize)...)}}, 2)
	require.Error(t, err)
	_, err = svc.UploadLampiran(ctx, 999, []dto.InformasiLampiranInput{{NamaAsli: "a.pdf", Data: pdf}}, 2)
	require.ErrorIs(t, err, apperror.ErrNotFound)

	// Minimal 1 file dan maksimal file per unggahan.
	_, err = svc.UploadLampiran(ctx, info.ID, nil, 2)
	require.Error(t, err)
	tooMany := make([]dto.InformasiLampiranInput, MaxInformasiLampiranFiles+1)
	for i := range tooMany {
		tooMany[i] = dto.InformasiLampiranInput{NamaAsli: "a.pdf", Data: pdf}
	}
	_, err = svc.UploadLampiran(ctx, info.ID, tooMany, 2)
	require.Error(t, err)

	meta, data, err := svc.DownloadLampiran(ctx, info.ID, res[0].ID)
	require.NoError(t, err)
	require.Equal(t, "panduan.pdf", meta.NamaAsli)
	require.Equal(t, pdf, data)

	_, _, err = svc.DownloadLampiran(ctx, 999, res[0].ID)
	require.ErrorIs(t, err, apperror.ErrNotFound)

	require.NoError(t, svc.DeleteLampiran(ctx, info.ID, res[0].ID))
	_, _, err = svc.DownloadLampiran(ctx, info.ID, res[0].ID)
	require.ErrorIs(t, err, apperror.ErrNotFound)
	_, err = os.Stat(filepath.Join(uploadDir, "informasi", "1"))
	// Direktori masih ada karena masih ada 1 lampiran lain.
	require.NoError(t, err)
	require.False(t, errors.Is(err, os.ErrNotExist))
}

func TestInformasiService_OfficeFileMagicValidation(t *testing.T) {
	repo := newFakeInformasiRepo()
	svc := NewInformasiService(repo, t.TempDir())
	ctx := context.Background()
	info, _ := svc.Create(ctx, &dto.CreateInformasiRequest{Kategori: "pengumuman", Judul: "Validasi File"}, 1)
	// Zip valid tapi bukan dokumen Word.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("random.txt")
	_, _ = w.Write([]byte("x"))
	_ = zw.Close()
	_, err := svc.UploadLampiran(ctx, info.ID, []dto.InformasiLampiranInput{{NamaAsli: "palsu.docx", Data: buf.Bytes()}}, 1)
	require.Error(t, err)
}
