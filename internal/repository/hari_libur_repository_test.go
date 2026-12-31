package repository

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func cleanHariLiburTables(t *testing.T) {
	t.Helper()
	_, err := testDB.Exec(context.Background(), "TRUNCATE TABLE hari_libur_sync_log RESTART IDENTITY CASCADE")
	require.NoError(t, err)
	_, err = testDB.Exec(context.Background(), "TRUNCATE TABLE hari_libur RESTART IDENTITY CASCADE")
	require.NoError(t, err)
}

func tglHariLibur(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	require.NoError(t, err)
	return d
}

func TestHariLiburRepository_CRUDAndFilterAktif(t *testing.T) {
	cleanHariLiburTables(t)
	ctx := context.Background()
	repo := NewHariLiburRepository(testDB)

	h := &entity.HariLibur{
		Tanggal: tglHariLibur(t, "2027-01-01"),
		Nama:    "Tahun Baru",
		Jenis:   "nasional",
		Sumber:  "manual",
		IsAktif: true,
	}
	require.NoError(t, repo.Create(ctx, h))
	require.Greater(t, h.ID, int64(0))
	require.NotZero(t, h.CreatedAt)

	// Duplikat tanggal ditolak constraint unik.
	err := repo.Create(ctx, &entity.HariLibur{Tanggal: tglHariLibur(t, "2027-01-01"), Nama: "Dup", Jenis: "nasional", IsAktif: true})
	require.Error(t, err)

	// Nonaktifkan -> tidak muncul di FindByRentang (dipakai perhitungan cuti/snapshot).
	h.IsAktif = false
	require.NoError(t, repo.Update(ctx, h))
	aktif, err := repo.FindByRentang(ctx, tglHariLibur(t, "2027-01-01"), tglHariLibur(t, "2027-01-31"))
	require.NoError(t, err)
	require.Empty(t, aktif)

	// FindAll dengan filter tetap menampilkan baris nonaktif.
	nonAktif := false
	all, err := repo.FindAll(ctx, HariLiburFilter{Tahun: 2027, IsAktif: &nonAktif, Search: "tahun"})
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Equal(t, "Tahun Baru", all[0].Nama)

	h.IsAktif = true
	h.Nama = "Tahun Baru Revisi"
	require.NoError(t, repo.Update(ctx, h))
	found, err := repo.FindByID(ctx, h.ID)
	require.NoError(t, err)
	require.Equal(t, "Tahun Baru Revisi", found.Nama)
	require.Equal(t, "manual", found.Sumber)

	counts, err := repo.CountAktifByYears(ctx, []int{2026, 2027})
	require.NoError(t, err)
	require.Equal(t, 0, counts[2026])
	require.Equal(t, 1, counts[2027])

	require.NoError(t, repo.Delete(ctx, h.ID))
	_, err = repo.FindByID(ctx, h.ID)
	require.Error(t, err)
}

func TestHariLiburRepository_UpsertManualBatch(t *testing.T) {
	cleanHariLiburTables(t)
	ctx := context.Background()
	repo := NewHariLiburRepository(testDB)

	entries := []entity.HariLiburEntry{
		{Tanggal: tglHariLibur(t, "2027-01-01"), Nama: "Tahun Baru", Jenis: "nasional"},
		{Tanggal: tglHariLibur(t, "2027-08-17"), Nama: "HUT RI", Jenis: "nasional"},
	}
	inserted, updated, err := repo.UpsertManualBatch(ctx, entries, nil)
	require.NoError(t, err)
	require.Equal(t, 2, inserted)
	require.Equal(t, 0, updated)

	// Keep foreign key valid: updated_by harus user yang ada, jadi gunakan nil pada update.
	entries[0].Nama = "Tahun Baru Revisi"
	inserted, updated, err = repo.UpsertManualBatch(ctx, entries[:1], nil)
	require.NoError(t, err)
	require.Equal(t, 0, inserted)
	require.Equal(t, 1, updated)
	rows, err := repo.FindAll(ctx, HariLiburFilter{Tahun: 2027})
	require.NoError(t, err)
	require.Equal(t, "Tahun Baru Revisi", rows[0].Nama)
	require.Equal(t, "manual", rows[0].Sumber)
	require.Nil(t, rows[0].UpdatedBy)
}

func TestHariLiburRepository_ApplySyncProtectsManualAndIsolasiTahun(t *testing.T) {
	cleanHariLiburTables(t)
	ctx := context.Background()
	repo := NewHariLiburRepository(testDB)

	seed := []*entity.HariLibur{
		{Tanggal: tglHariLibur(t, "2027-01-02"), Nama: "Manual Tetap", Jenis: "nasional", Sumber: "manual", IsAktif: true},
		{Tanggal: tglHariLibur(t, "2027-01-03"), Nama: "Lama", Jenis: "nasional", Sumber: "sync", IsAktif: true},
		{Tanggal: tglHariLibur(t, "2027-01-04"), Nama: "Akan Hilang", Jenis: "nasional", Sumber: "sync", IsAktif: true},
		{Tanggal: tglHariLibur(t, "2026-12-25"), Nama: "Natal Lama", Jenis: "nasional", Sumber: "sync", IsAktif: true},
	}
	for _, h := range seed {
		require.NoError(t, repo.Create(ctx, h))
	}

	entries := []entity.HariLiburEntry{
		{Tanggal: tglHariLibur(t, "2027-01-01"), Nama: "Tahun Baru", Jenis: "nasional"},
		{Tanggal: tglHariLibur(t, "2027-01-02"), Nama: "Coba Timpa", Jenis: "nasional"},
		{Tanggal: tglHariLibur(t, "2027-01-03"), Nama: "Revisi Nama", Jenis: "cuti_bersama"},
	}
	stats, err := repo.ApplySync(ctx, entries, []int{2027}, nil)
	require.NoError(t, err)
	require.Equal(t, 1, stats.Baru)
	require.Equal(t, 1, stats.Diperbarui)
	require.Equal(t, 1, stats.Dinonaktifkan)
	require.Equal(t, 1, stats.DilewatiManual)

	all2027, err := repo.FindAll(ctx, HariLiburFilter{Tahun: 2027})
	require.NoError(t, err)
	byDate := map[string]*entity.HariLibur{}
	for _, h := range all2027 {
		byDate[h.Tanggal.Format("2006-01-02")] = h
	}
	require.Equal(t, "manual", byDate["2027-01-02"].Sumber)
	require.Equal(t, "Manual Tetap", byDate["2027-01-02"].Nama)
	require.True(t, byDate["2027-01-02"].IsAktif)
	require.Equal(t, "Revisi Nama", byDate["2027-01-03"].Nama)
	require.Equal(t, "cuti_bersama", byDate["2027-01-03"].Jenis)
	require.False(t, byDate["2027-01-04"].IsAktif)
	require.NotNil(t, byDate["2027-01-01"])

	all2026, err := repo.FindAll(ctx, HariLiburFilter{Tahun: 2026})
	require.NoError(t, err)
	require.Len(t, all2026, 1)
	require.True(t, all2026[0].IsAktif, "tahun non-target tidak boleh diubah")
}

func TestHariLiburRepository_SyncLog(t *testing.T) {
	cleanHariLiburTables(t)
	ctx := context.Background()
	repo := NewHariLiburRepository(testDB)

	started := time.Now().Add(-time.Minute)
	finished := time.Now()
	_, err := repo.LatestSyncLog(ctx)
	require.Error(t, err)

	log := &entity.HariLiburSyncLog{
		Status:               "success",
		SumberURL:            "https://example.com/feed",
		TahunTarget:          []int{2026, 2027},
		JumlahBaru:           2,
		JumlahDiperbarui:     1,
		JumlahDinonaktifkan:  3,
		JumlahDilewatiManual: 4,
		StartedAt:            started,
		FinishedAt:           &finished,
	}
	require.NoError(t, repo.CreateSyncLog(ctx, log))
	require.Greater(t, log.ID, int64(0))

	latest, err := repo.LatestSyncLog(ctx)
	require.NoError(t, err)
	require.Equal(t, log.ID, latest.ID)
	require.Equal(t, "success", latest.Status)
	require.Equal(t, "https://example.com/feed", latest.SumberURL)
	require.Equal(t, []int{2026, 2027}, latest.TahunTarget)
	require.Equal(t, 2, latest.JumlahBaru)
	require.Equal(t, 4, latest.JumlahDilewatiManual)
	require.Empty(t, latest.PesanError)

	// Pastikan JSONB valid tersimpan.
	var raw []byte
	require.NoError(t, testDB.QueryRow(ctx, "SELECT tahun_target FROM hari_libur_sync_log WHERE id=$1", log.ID).Scan(&raw))
	var years []int
	require.NoError(t, json.Unmarshal(raw, &years))
	require.Equal(t, []int{2026, 2027}, years)
}
