package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func cleanSuratTugasTables(t *testing.T) {
	t.Helper()
	_, err := testDB.Exec(context.Background(), `
		TRUNCATE TABLE surat_tugas_peserta, surat_tugas RESTART IDENTITY CASCADE;
		DELETE FROM nomor_surat WHERE source_type = 'surat_tugas';
		INSERT INTO jenis_surat (kode, nama_label) VALUES ('spt', 'Surat Perintah Tugas')
		ON CONFLICT (kode) DO NOTHING;
	`)
	require.NoError(t, err)
}

func ptrIntRepo(v int) *int       { return &v }
func ptrStrRepo(v string) *string { return &v }

func baseSuratTugasRepo(tahun int, tanggal time.Time, nomorUrut *int, nomorSurat *string) *entity.SuratTugas {
	return &entity.SuratTugas{
		TahunSurat:           tahun,
		NomorUrut:            nomorUrut,
		NomorSurat:           nomorSurat,
		TanggalSurat:         tanggal,
		Perihal:              "Rapat Koordinasi",
		Dasar:                []string{"Dasar satu", "Dasar dua"},
		Untuk:                "Menghadiri rapat koordinasi; Melaporkan hasil",
		UntukItems:           []string{"Menghadiri rapat koordinasi", "Melaporkan hasil"},
		TujuanDaerah:         "Banjarbaru",
		TempatTujuan:         "Aula Dinas Pendidikan",
		TanggalMulai:         tanggal,
		TanggalSelesai:       tanggal.AddDate(0, 0, 1),
		PengajuNama:          ptrStrRepo("Budi Pengaju"),
		DitetapkanDi:         "Banjarbaru",
		PenandatanganLabel:   "KEPALA DINAS",
		PenandatanganNama:    "Pejabat Uji",
		PenandatanganPangkat: ptrStrRepo("Pembina"),
		PenandatanganNIP:     "197001011990031001",
		ParafHierarki:        []string{"Kepala Bidang", "Kepala Seksi"},
		Peserta: []entity.SuratTugasPeserta{
			{Nama: "Pegawai Satu", NIP: "111", Jabatan: "Analis", Urutan: 1},
			{Nama: "Pegawai Dua", NIP: "222", Jabatan: "Penata", Urutan: 2},
		},
	}
}

func ensurePegawaiRepoTest(t *testing.T, nip, nama string) int {
	t.Helper()
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `INSERT INTO status_pegawai (id, nama_status) VALUES (990002, 'SPT Test') ON CONFLICT DO NOTHING`)
	require.NoError(t, err)
	var statusID int
	require.NoError(t, testDB.QueryRow(ctx, `SELECT id FROM status_pegawai WHERE nama_status = 'SPT Test'`).Scan(&statusID))
	_, err = testDB.Exec(ctx, `SELECT setval(pg_get_serial_sequence('pegawai','id'), COALESCE((SELECT MAX(id) FROM pegawai), 0) + 1, false)`)
	require.NoError(t, err)
	var id int
	err = testDB.QueryRow(ctx, `
		INSERT INTO pegawai (nip, nama, status_pegawai_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (nip) WHERE deleted_at IS NULL DO UPDATE SET nama = EXCLUDED.nama
		RETURNING id
	`, nip, nama, statusID).Scan(&id)
	require.NoError(t, err)
	return id
}

func TestSuratTugasRepository_CRUDSearchPaginationSoftDelete(t *testing.T) {
	cleanSuratTugasTables(t)
	repo := NewSuratTugasRepository(testDB)
	ctx := context.Background()

	pegawaiID := ensurePegawaiRepoTest(t, "999900000000000001", "Pegawai Filter Uji")
	pegawaiID2 := ensurePegawaiRepoTest(t, "999900000000000002", "Pegawai Lain Uji")

	jan := baseSuratTugasRepo(2026, time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), ptrIntRepo(1099), ptrStrRepo("800/1099/DIS/2026"))
	jan.Perihal = "Rapat Koordinasi Awal Tahun"
	jan.Peserta[0].PegawaiID = &pegawaiID
	jan.Peserta[0].Nama = "Pegawai Filter Uji"
	require.NoError(t, repo.Create(ctx, jan, SuratTugasCreateOptions{}))
	require.Greater(t, jan.ID, int64(0))
	require.Len(t, jan.Peserta, 2)
	require.NotZero(t, jan.Peserta[0].ID)

	feb := baseSuratTugasRepo(2026, time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC), ptrIntRepo(1100), ptrStrRepo("800/1100/DIS/2026"))
	feb.Perihal = "Rapat Koordinasi Februari"
	feb.TujuanDaerah = "Surabaya"
	feb.Peserta[0].PegawaiID = &pegawaiID2
	require.NoError(t, repo.Create(ctx, feb, SuratTugasCreateOptions{}))

	// Search perihal, peserta, dan pengaju.
	list, total, err := repo.FindAll(ctx, SuratTugasFilter{Search: "Pegawai Filter Uji", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, jan.ID, list[0].ID)
	require.Len(t, list[0].Peserta, 2)

	list, total, err = repo.FindAll(ctx, SuratTugasFilter{Search: "Budi Pengaju", Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 2, total)

	// Filter tahun + peserta (dipakai RBAC pegawai).
	tahun := 2026
	list, total, err = repo.FindAll(ctx, SuratTugasFilter{Tahun: &tahun, PegawaiID: &pegawaiID, Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, jan.ID, list[0].ID)

	list, total, err = repo.FindAll(ctx, SuratTugasFilter{Limit: 1, Offset: 1})
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, list, 1)

	// Detail & update mengganti peserta.
	got, err := repo.FindByID(ctx, jan.ID)
	require.NoError(t, err)
	require.Equal(t, "Rapat Koordinasi Awal Tahun", got.Perihal)
	require.Equal(t, []string{"Dasar satu", "Dasar dua"}, got.Dasar)
	require.Equal(t, []string{"Menghadiri rapat koordinasi", "Melaporkan hasil"}, got.UntukItems)
	require.Equal(t, []string{"Kepala Bidang", "Kepala Seksi"}, got.ParafHierarki)
	require.Equal(t, "Budi Pengaju", *got.PengajuNama)

	jan.Perihal = "Rapat Koordinasi Revisi"
	jan.Peserta = []entity.SuratTugasPeserta{{PegawaiID: &pegawaiID2, Nama: "Pegawai Pengganti", NIP: "333", Jabatan: "Arsiparis", Urutan: 1}}
	jan.UpdatedBy = nil
	require.NoError(t, repo.Update(ctx, jan, SuratTugasCreateOptions{}))
	got, err = repo.FindByID(ctx, jan.ID)
	require.NoError(t, err)
	require.Equal(t, "Rapat Koordinasi Revisi", got.Perihal)
	require.Len(t, got.Peserta, 1)
	require.Equal(t, "Pegawai Pengganti", got.Peserta[0].Nama)

	// Soft delete: tidak tampil di list/detail, tetapi nomor boleh dipakai ulang.
	require.NoError(t, repo.SoftDelete(ctx, jan.ID, 0))
	_, err = repo.FindByID(ctx, jan.ID)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	list, total, err = repo.FindAll(ctx, SuratTugasFilter{Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, feb.ID, list[0].ID)

	reuse := baseSuratTugasRepo(2026, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), ptrIntRepo(1099), ptrStrRepo("800/1099/DIS/2026"))
	require.NoError(t, repo.Create(ctx, reuse, SuratTugasCreateOptions{}), "nomor dari SPT terhapus boleh dipakai ulang")

	// Error update/delete data tidak ada / terhapus.
	require.ErrorIs(t, repo.Update(ctx, &entity.SuratTugas{ID: jan.ID}, SuratTugasCreateOptions{}), pgx.ErrNoRows)
	require.ErrorIs(t, repo.SoftDelete(ctx, jan.ID, 0), pgx.ErrNoRows)
}

func TestSuratTugasRepository_UniqueParsialDanValidasiTanggalDB(t *testing.T) {
	cleanSuratTugasTables(t)
	repo := NewSuratTugasRepository(testDB)
	ctx := context.Background()

	first := baseSuratTugasRepo(2026, time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), ptrIntRepo(50), ptrStrRepo("800/50/DIS/2026"))
	require.NoError(t, repo.Create(ctx, first, SuratTugasCreateOptions{}))

	dupUrut := baseSuratTugasRepo(2026, time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC), ptrIntRepo(50), ptrStrRepo("800/51/DIS/2026"))
	dupUrut.Peserta = nil
	require.Error(t, repo.Create(ctx, dupUrut, SuratTugasCreateOptions{}))

	dupNomor := baseSuratTugasRepo(2026, time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC), ptrIntRepo(51), ptrStrRepo("800/50/DIS/2026"))
	dupNomor.Peserta = nil
	require.Error(t, repo.Create(ctx, dupNomor, SuratTugasCreateOptions{}))

	// Nomor kosong dan null boleh berulang.
	for i := 0; i < 2; i++ {
		kosong := baseSuratTugasRepo(2026, time.Date(2026, 4, 4+i, 0, 0, 0, 0, time.UTC), nil, nil)
		kosong.Peserta = nil
		require.NoError(t, repo.Create(ctx, kosong, SuratTugasCreateOptions{}))
	}
	for i := 0; i < 2; i++ {
		kosong := baseSuratTugasRepo(2026, time.Date(2026, 4, 6+i, 0, 0, 0, 0, time.UTC), nil, ptrStrRepo(""))
		kosong.Peserta = nil
		require.NoError(t, repo.Create(ctx, kosong, SuratTugasCreateOptions{}))
	}

	// Constraint tanggal selesai >= tanggal mulai.
	invalid := baseSuratTugasRepo(2026, time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), ptrIntRepo(77), ptrStrRepo("800/77/DIS/2026"))
	invalid.TanggalMulai = time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)
	invalid.TanggalSelesai = time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)
	invalid.Peserta = nil
	err := repo.Create(ctx, invalid, SuratTugasCreateOptions{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "chk_surat_tugas_tanggal")
}

func TestSuratTugasRepository_AutoNomorKontinuLintasBulanDanTahun(t *testing.T) {
	cleanSuratTugasTables(t)
	repo := NewSuratTugasRepository(testDB)
	ctx := context.Background()
	format := func(urut, tahun int) string {
		return fmt.Sprintf("800/%d/DIS/%d", urut, tahun)
	}

	// Nomor awal 1000 dan lanjut lintas bulan.
	jan := baseSuratTugasRepo(2026, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), nil, nil)
	jan.Peserta = nil
	require.NoError(t, repo.Create(ctx, jan, SuratTugasCreateOptions{
		AutoNomor: true, NomorAwal: 1000, FormatNomor: format,
	}))
	require.Equal(t, 1000, *jan.NomorUrut)
	require.Equal(t, "800/1000/DIS/2026", *jan.NomorSurat)

	feb := baseSuratTugasRepo(2026, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), nil, nil)
	feb.Peserta = nil
	require.NoError(t, repo.Create(ctx, feb, SuratTugasCreateOptions{
		AutoNomor: true, NomorAwal: 1000, FormatNomor: format,
	}))
	require.Equal(t, 1001, *feb.NomorUrut)

	// Uji eksplisit: SPT terakhir Januari 1099 -> SPT pertama Februari 1100.
	cleanSuratTugasTables(t)
	jan1099 := baseSuratTugasRepo(2026, time.Date(2026, 1, 30, 0, 0, 0, 0, time.UTC), nil, nil)
	jan1099.Peserta = nil
	require.NoError(t, repo.Create(ctx, jan1099, SuratTugasCreateOptions{
		AutoNomor: true, NomorAwal: 1099, FormatNomor: format,
	}))
	require.Equal(t, 1099, *jan1099.NomorUrut)
	feb1100 := baseSuratTugasRepo(2026, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), nil, nil)
	feb1100.Peserta = nil
	require.NoError(t, repo.Create(ctx, feb1100, SuratTugasCreateOptions{
		AutoNomor: true, NomorAwal: 1, FormatNomor: format,
	}))
	require.Equal(t, 1100, *feb1100.NomorUrut)
	require.Equal(t, "800/1100/DIS/2026", *feb1100.NomorSurat)

	// Ganti tahun kalender -> reset ke nomor awal.
	jan2027 := baseSuratTugasRepo(2027, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), nil, nil)
	jan2027.Peserta = nil
	require.NoError(t, repo.Create(ctx, jan2027, SuratTugasCreateOptions{
		AutoNomor: true, NomorAwal: 1000, FormatNomor: format,
	}))
	require.Equal(t, 1000, *jan2027.NomorUrut)

	next, err := repo.NextNomorUrut(ctx, 2026, 1)
	require.NoError(t, err)
	require.Equal(t, 1101, next)
	next, err = repo.NextNomorUrut(ctx, 2028, 250)
	require.NoError(t, err)
	require.Equal(t, 250, next)
}

func TestSuratTugasRepository_AutoNomorParalelTidakTabrakan(t *testing.T) {
	cleanSuratTugasTables(t)
	repo := NewSuratTugasRepository(testDB)
	ctx := context.Background()

	const n = 6
	var wg sync.WaitGroup
	errs := make(chan error, n)
	uruts := make(chan int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			st := baseSuratTugasRepo(2026, time.Date(2026, 6, 1+i, 0, 0, 0, 0, time.UTC), nil, nil)
			st.Peserta = nil
			err := repo.Create(ctx, st, SuratTugasCreateOptions{
				AutoNomor: true, NomorAwal: 1,
				FormatNomor: func(urut, tahun int) string { return fmt.Sprintf("800/%d/DIS/%d", urut, tahun) },
			})
			if err != nil {
				errs <- err
				return
			}
			uruts <- *st.NomorUrut
		}(i)
	}
	wg.Wait()
	close(errs)
	close(uruts)
	for err := range errs {
		require.NoError(t, err)
	}
	seen := map[int]bool{}
	for u := range uruts {
		require.False(t, seen[u], "nomor urut %d duplikat", u)
		seen[u] = true
	}
	require.Len(t, seen, n)
}
