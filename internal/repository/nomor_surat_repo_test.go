package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func seedJenisSuratUji(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `INSERT INTO jenis_surat (kode, nama_label) VALUES
		('nota_dinas','Nota Dinas'), ('surat_keluar','Surat Keluar'),
		('sk','Surat Keputusan'), ('order','Order')
		ON CONFLICT (kode) DO NOTHING`)
	require.NoError(t, err)
}

func ensureNomorSuratTestUser(t *testing.T) int {
	t.Helper()
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (990001, 'Aktif Uji Nomor')
		ON CONFLICT (id) DO NOTHING;
		INSERT INTO pegawai (id, nip, nama, status_pegawai_id)
		VALUES (990001, '990001990001990001', 'Pengguna Uji Nomor', 990001)
		ON CONFLICT (id) DO NOTHING;
		INSERT INTO users (id, pegawai_id, password, role, is_active, must_change_password)
		VALUES (990001, 990001, 'hash', 'admin', true, false)
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err)
	return 990001
}

func cleanNomorSuratUji(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `TRUNCATE TABLE nomor_surat RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
	seedJenisSuratUji(t)
	ensureNomorSuratTestUser(t)
}

func newTestNomorSurat(jenisID int64, tahun int) *entity.NomorSurat {
	return &entity.NomorSurat{
		JenisID:         jenisID,
		Tahun:           tahun,
		Perihal:         "Uji nomor surat",
		BidangNama:      "Sekretariat",
		PengajuNama:     "Pengaju Uji",
		TanggalSurat:    timeDate(2026, 1, 15),
		Status:          "terbit",
		SourceType:      "standalone",
		KodeKlasifikasi: "800",
	}
}

func timeDate(y int, m, d int) (t time.Time) {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

func formatNomorUji(ns *entity.NomorSurat) string {
	return fmt.Sprintf("800/%s/%d", strconvNomor(ns), ns.Tahun)
}

func strconvNomor(ns *entity.NomorSurat) string {
	if ns.NomorUrut == nil {
		return "draft"
	}
	return fmt.Sprintf("%d", *ns.NomorUrut)
}

func TestNomorSuratRepository_ConcurrencyIsolationDanBatal(t *testing.T) {
	cleanNomorSuratUji(t)
	ctx := context.Background()
	repo := NewNomorSuratRepository(testDB)
	jenisRepo := NewJenisSuratRepository(testDB)

	nota, err := jenisRepo.FindByKode(ctx, "nota_dinas")
	require.NoError(t, err)
	sk, err := jenisRepo.FindByKode(ctx, "sk")
	require.NoError(t, err)

	const n = 10
	var wg sync.WaitGroup
	errs := make(chan error, n)
	results := make(chan int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ns := newTestNomorSurat(nota.ID, 2026)
			ns.Perihal = fmt.Sprintf("Paralel %d", i)
			if err := repo.Create(ctx, ns, nota, formatNomorUji); err != nil {
				errs <- err
				return
			}
			results <- *ns.NomorUrut
		}(i)
	}
	wg.Wait()
	close(errs)
	close(results)
	for err := range errs {
		require.NoError(t, err)
	}
	seen := map[int]bool{}
	for nomor := range results {
		require.False(t, seen[nomor], "nomor %d duplikat", nomor)
		seen[nomor] = true
	}
	require.Len(t, seen, n)

	// Isolasi antar jenis & tahun.
	nsSK2026 := newTestNomorSurat(sk.ID, 2026)
	require.NoError(t, repo.Create(ctx, nsSK2026, sk, formatNomorUji))
	require.Equal(t, 1, *nsSK2026.NomorUrut)
	nsNota2027 := newTestNomorSurat(nota.ID, 2027)
	require.NoError(t, repo.Create(ctx, nsNota2027, nota, formatNomorUji))
	require.Equal(t, 1, *nsNota2027.NomorUrut)

	// Nomor batal tetap dihitung dan tidak dipakai ulang.
	require.NoError(t, repo.Cancel(ctx, nsNota2027.ID, nota.ID, "Salah input", ensureNomorSuratTestUser(t)))
	nsBerikut := newTestNomorSurat(nota.ID, 2027)
	require.NoError(t, repo.Create(ctx, nsBerikut, nota, formatNomorUji))
	require.Equal(t, 2, *nsBerikut.NomorUrut)

	// next-number juga mempertimbangkan batal.
	next, err := repo.NextNomor(ctx, nota, 2027, "")
	require.NoError(t, err)
	require.Equal(t, 3, next)
}

func TestNomorSuratRepository_StatusDanSoftDelete(t *testing.T) {
	cleanNomorSuratUji(t)
	ctx := context.Background()
	repo := NewNomorSuratRepository(testDB)
	jenisRepo := NewJenisSuratRepository(testDB)
	nota, err := jenisRepo.FindByKode(ctx, "nota_dinas")
	require.NoError(t, err)

	draft := newTestNomorSurat(nota.ID, 2026)
	draft.Status = "draft"
	require.NoError(t, repo.Create(ctx, draft, nota, formatNomorUji))
	require.Nil(t, draft.NomorUrut)

	// Draft dapat dihapus, terbit tidak.
	require.NoError(t, repo.SoftDelete(ctx, nota.ID, draft.ID, ensureNomorSuratTestUser(t)))
	_, err = repo.FindByID(ctx, nota.ID, draft.ID)
	require.Error(t, err)

	publishedDraft := newTestNomorSurat(nota.ID, 2026)
	publishedDraft.Status = "draft"
	require.NoError(t, repo.Create(ctx, publishedDraft, nota, formatNomorUji))
	require.NoError(t, repo.Publish(ctx, publishedDraft.ID, nota.ID, nota, formatNomorUji, ensureNomorSuratTestUser(t)))
	got, err := repo.FindByID(ctx, nota.ID, publishedDraft.ID)
	require.NoError(t, err)
	require.Equal(t, "terbit", got.Status)
	require.NotNil(t, got.NomorUrut)
	require.Equal(t, 1, *got.NomorUrut)
	require.ErrorIs(t, repo.SoftDelete(ctx, nota.ID, publishedDraft.ID, ensureNomorSuratTestUser(t)), ErrInvalidNomorSuratState)
}
