package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInstansiRepository_UpdateFieldSPPD(t *testing.T) {
	ctx := context.Background()
	repo := NewInstansiRepository(testDB)
	userId := ensureNomorSuratTestUser(t)
	_, err := testDB.Exec(ctx, `INSERT INTO pengaturan_instansi (id, pemprov, dinas, alamat, kota)
		VALUES (1, 'PEMERINTAH UJI', 'DINAS UJI', 'ALAMAT UJI', 'KOTA UJI')
		ON CONFLICT (id) DO NOTHING`)
	require.NoError(t, err)
	before, err := repo.Get(ctx)
	require.NoError(t, err)

	updated := *before
	updated.JudulSPPD = "SPD Uji"
	updated.TampilkanPangkatPASPPD = true
	updated.TeksPerhatianSPPD = "Perhatian uji"
	updated.PALabel = "Pengguna Anggaran Uji"
	updated.PPKLabel = "PPK Uji"
	updated.BendaharaNama = "Bendahara Uji"
	updated.BendaharaNIP = "111"
	updated.PPTKNama = "PPTK Uji"
	updated.PPTKNIP = "222"
	require.NoError(t, repo.Update(ctx, &updated, userId))
	defer func() { _ = repo.Update(ctx, before, userId) }()

	got, err := repo.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, "SPD Uji", got.JudulSPPD)
	require.True(t, got.TampilkanPangkatPASPPD)
	require.Equal(t, "Perhatian uji", got.TeksPerhatianSPPD)
	require.Equal(t, "Pengguna Anggaran Uji", got.PALabel)
	require.Equal(t, "PPK Uji", got.PPKLabel)
	require.Equal(t, "Bendahara Uji", got.BendaharaNama)
	require.Equal(t, "PPTK Uji", got.PPTKNama)
}
