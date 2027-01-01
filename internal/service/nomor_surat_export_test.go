package service

import (
	"context"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestEnrichSuratKeluarExportRowsNamaPanggilanDanBidang(t *testing.T) {
	pegawai := newFakePegawaiSPT()
	pegawai.lengkap[11] = &entity.PegawaiLengkap{
		ID: 11, NIP: "198911282025212111", Nama: "Kiki Wulandari, S.Kom",
		NamaPanggilan: "Kiki", SatuanKerjaAlias: "UMPEG",
	}
	pegawai.lengkap[12] = &entity.PegawaiLengkap{
		ID: 12, NIP: "196812251998031004", Nama: "Iwan Fitriady, SH, MH",
		NamaPanggilan: "Iwan", JabatanNama: "Kepala Dinas Pariwisata",
		SatuanKerjaAlias: "DISPAR",
	}
	id11, id12 := 11, 12
	svc := &nomorSuratService{pegawaiRepo: pegawai}
	rows := []*entity.NomorSurat{
		{
			ID:               1,
			PengajuPegawaiID: &id11,
			PengajuNama:      "Kiki Wulandari, S.Kom",
			BidangNama:       "",
			Keterangan:       "free text lama",
		},
		{
			ID:               2,
			PengajuPegawaiID: &id12,
			PengajuNama:      "Iwan Fitriady, SH, MH",
			BidangNama:       "",
		},
		{
			ID:          3,
			PengajuNama: "Standalone",
			BidangNama:  "Sekretariat",
			Keterangan:  "free text",
		},
		{
			ID:         4,
			BidangNama: "Sekretariat",
			Keterangan: "tetap",
		},
	}
	out := svc.enrichSuratKeluarExportRows(context.Background(), rows)
	require.Len(t, out, 4)
	require.NotSame(t, rows[0], out[0])
	require.Equal(t, "Kiki", out[0].Keterangan)
	require.Equal(t, "UMPEG", out[0].BidangNama)
	require.Equal(t, "Iwan", out[1].Keterangan)
	require.Equal(t, "KADIS", out[1].BidangNama)
	require.Equal(t, "Standalone", out[2].Keterangan)
	require.Equal(t, "Sekretariat", out[2].BidangNama)
	require.Equal(t, "tetap", out[3].Keterangan)
	require.Equal(t, "Sekretariat", out[3].BidangNama)
}
