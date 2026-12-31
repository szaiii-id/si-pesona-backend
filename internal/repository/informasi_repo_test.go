package repository

import (
	"context"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func pgxErrNoRows() error { return pgx.ErrNoRows }

func cleanInformasiTables(t *testing.T) {
	t.Helper()
	_, err := testDB.Exec(context.Background(), "TRUNCATE TABLE lampiran_informasi, informasi RESTART IDENTITY CASCADE")
	require.NoError(t, err)
}

func TestInformasiRepository_CRUDSearchPaginationSoftDelete(t *testing.T) {
	cleanInformasiTables(t)
	repo := NewInformasiRepository(testDB)
	ctx := context.Background()

	items := []*entity.Informasi{
		{Kategori: "pengumuman", Judul: "Rapat Koordinasi Bulanan", Deskripsi: "Undangan rapat", Catatan: "Wajib hadir"},
		{Kategori: "pengumuman", Judul: "Libur Nasional 2027", Deskripsi: "Jadwal libur", Catatan: ""},
		{Kategori: "perpustakaan", Judul: "Panduan Diskon 100%", Deskripsi: "Dokumen panduan", Catatan: "Internal"},
	}
	for _, item := range items {
		require.NoError(t, repo.Create(ctx, item))
		require.Greater(t, item.ID, int64(0))
	}

	// Filter kategori + pagination.
	list, total, err := repo.FindAll(ctx, InformasiFilter{Kategori: "pengumuman", Limit: 1, Offset: 0})
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, list, 1)

	list, total, err = repo.FindAll(ctx, InformasiFilter{Kategori: "pengumuman", Limit: 1, Offset: 1})
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, list, 1)

	// Search judul/deskripsi/catatan.
	list, total, err = repo.FindAll(ctx, InformasiFilter{Search: "koordinasi", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, "Rapat Koordinasi Bulanan", list[0].Judul)

	list, total, err = repo.FindAll(ctx, InformasiFilter{Search: "internal", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, "perpustakaan", list[0].Kategori)

	// Karakter wildcard di-escape.
	list, total, err = repo.FindAll(ctx, InformasiFilter{Search: "100%", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, "Panduan Diskon 100%", list[0].Judul)

	list, total, err = repo.FindAll(ctx, InformasiFilter{Search: "%", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total, "wildcard % harus dicari literal, bukan semua data")

	// Update.
	info := &entity.Informasi{
		ID: items[0].ID, Kategori: "pengumuman", Judul: "Rapat Koordinasi Revisi",
		Deskripsi: "Deskripsi baru", Catatan: "Catatan baru", UpdatedBy: nil,
	}
	require.NoError(t, repo.Update(ctx, info))
	got, err := repo.FindByID(ctx, items[0].ID)
	require.NoError(t, err)
	require.Equal(t, "Rapat Koordinasi Revisi", got.Judul)
	require.Equal(t, "Catatan baru", got.Catatan)

	// Soft delete.
	require.NoError(t, repo.SoftDelete(ctx, items[1].ID, 0))
	_, err = repo.FindByID(ctx, items[1].ID)
	require.ErrorIs(t, err, pgxErrNoRows())
	list, total, err = repo.FindAll(ctx, InformasiFilter{Kategori: "pengumuman", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, list, 1)

	// Update/delete data yang sudah deleted -> no rows.
	require.Error(t, repo.Update(ctx, &entity.Informasi{ID: items[1].ID, Kategori: "pengumuman", Judul: "X"}))
	require.Error(t, repo.SoftDelete(ctx, items[1].ID, 0))
}

func TestInformasiRepository_LampiranBatchAndQueries(t *testing.T) {
	cleanInformasiTables(t)
	repo := NewInformasiRepository(testDB)
	ctx := context.Background()

	info := &entity.Informasi{Kategori: "perpustakaan", Judul: "Buku Panduan", Deskripsi: "Panduan lengkap"}
	require.NoError(t, repo.Create(ctx, info))

	lampiran := []*entity.LampiranInformasi{
		{InformasiID: info.ID, NamaAsli: "panduan.pdf", Path: "informasi/1/a.pdf", MimeType: "application/pdf", Ukuran: 100},
		{InformasiID: info.ID, NamaAsli: "lampiran.docx", Path: "informasi/1/b.docx", MimeType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Ukuran: 200},
	}
	require.NoError(t, repo.CreateLampiranBatch(ctx, lampiran))
	for _, l := range lampiran {
		require.Greater(t, l.ID, int64(0))
		require.False(t, l.CreatedAt.IsZero())
	}

	byParent, err := repo.FindLampiranByInformasiID(ctx, info.ID)
	require.NoError(t, err)
	require.Len(t, byParent, 2)

	byIDs, err := repo.FindLampiranByInformasiIDs(ctx, []int64{info.ID, 999})
	require.NoError(t, err)
	require.Len(t, byIDs[info.ID], 2)
	require.Empty(t, byIDs[999])

	meta, err := repo.FindLampiranByID(ctx, info.ID, lampiran[0].ID)
	require.NoError(t, err)
	require.Equal(t, "panduan.pdf", meta.NamaAsli)

	// Setelah parent soft-delete, lampiran tidak boleh bisa diakses lewat FindLampiranByID.
	require.NoError(t, repo.SoftDelete(ctx, info.ID, 0))
	_, err = repo.FindLampiranByID(ctx, info.ID, lampiran[0].ID)
	require.ErrorIs(t, err, pgxErrNoRows())

	// Delete lampiran tetap berfungsi untuk data ada.
	other := &entity.Informasi{Kategori: "pengumuman", Judul: "Info Lain", Deskripsi: ""}
	require.NoError(t, repo.Create(ctx, other))
	l := &entity.LampiranInformasi{InformasiID: other.ID, NamaAsli: "x.pdf", Path: "informasi/2/x.pdf", MimeType: "application/pdf", Ukuran: 10}
	require.NoError(t, repo.CreateLampiranBatch(ctx, []*entity.LampiranInformasi{l}))
	require.NoError(t, repo.DeleteLampiran(ctx, l.ID))
	require.Error(t, repo.DeleteLampiran(ctx, l.ID))

}
