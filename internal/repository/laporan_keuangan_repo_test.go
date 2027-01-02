package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestLaporanKeuanganRepository_FindRekapRincianBiaya(t *testing.T) {
	pegawaiID, _, _ := setupPengajuanCutiForeignKey(t)
	ctx := context.Background()
	sppdRepo := NewSppdRepository(testDB)
	rincianRepo := NewRincianBiayaRepository(testDB)
	kwitansiRepo := NewKwitansiRepository(testDB)
	keuanganRepo := NewLaporanKeuanganRepository(testDB)

	buat := func(pegawai int, tahun int, tanggal time.Time, status string, rincianStatus string) (*entity.Sppd, *entity.SppdRincianBiaya) {
		sp := &entity.Sppd{
			PegawaiID: pegawai, TahunSurat: tahun, TanggalDikeluarkan: tanggal,
			TanggalBerangkat: tanggal, TanggalKembali: tanggal, LamaHari: 1,
			PegawaiNama: "Snapshot Pegawai", PegawaiLabelIdentitas: "NIP",
			PegawaiNomorIdentitas: "199001012020011001", PegawaiSatuanKerja: "Satuan Snapshot",
			Perihal: "Perjalanan", KodeKlasifikasi: "800.1", KodeInstansi: "DISPAR",
			KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02", NamaSubKegiatan: "Sub Snapshot",
			Status: "draft", Pengikut: []entity.SppdPengikut{},
		}
		require.NoError(t, sppdRepo.Create(ctx, sp))
		if status == "terbit" || status == "selesai" {
			var jenisID int64
			require.NoError(t, testDB.QueryRow(ctx, `
				INSERT INTO jenis_surat (kode, nama_label, mode_penomoran, nomor_awal)
				VALUES ('sppd', 'SPPD', 'auto', 1)
				ON CONFLICT (kode) DO UPDATE SET nama_label = EXCLUDED.nama_label
				RETURNING id
			`).Scan(&jenisID))
			var urut int
			require.NoError(t, testDB.QueryRow(ctx, `
				SELECT COALESCE(MAX(nomor_urut), 0) + 1 FROM nomor_surat WHERE jenis_id = $1 AND tahun = $2
			`, jenisID, tahun).Scan(&urut))
			var nsID int64
			require.NoError(t, testDB.QueryRow(ctx, `
				INSERT INTO nomor_surat (
					jenis_id, tahun, nomor_urut, kode_klasifikasi, kode_instansi, nomor_lengkap,
					tanggal_surat, perihal, source_type, source_id, status
				) VALUES ($1,$2,$3,'800.1','DISPAR',$4,$5,'Perjalanan','sppd',$6,'terbit')
				RETURNING id
			`, jenisID, tahun, urut, fmt.Sprintf("800.1/%04d/DISPAR/%d", urut, tahun), tanggal, sp.ID).Scan(&nsID))
			_, err := testDB.Exec(ctx, `UPDATE sppd SET status=$2, nomor_surat_id=$3 WHERE id=$1`, sp.ID, status, nsID)
			require.NoError(t, err)
		} else {
			_, err := testDB.Exec(ctx, `UPDATE sppd SET status=$2 WHERE id=$1`, sp.ID, status)
			require.NoError(t, err)
		}
		r := &entity.SppdRincianBiaya{
			SPPDID: sp.ID, TanggalLampiran: tanggal, Status: "draft",
			PALabel: "Pengguna Anggaran",
			Items: []entity.SppdRincianBiayaItem{
				{UraianBiaya: "Tiket", Qty: 2, Satuan: "kali", TarifSatuan: 100000, IsPengeluaranRiil: true},
				{UraianBiaya: "Lokal", Qty: 1, Satuan: "hari", TarifSatuan: 50000},
			},
		}
		require.NoError(t, rincianRepo.Save(ctx, r))
		require.NoError(t, rincianRepo.UpdateStatus(ctx, r.ID, rincianStatus, "", 1))
		return sp, r
	}

	sp1, r1 := buat(pegawaiID, 2099, time.Date(2099, 12, 15, 0, 0, 0, 0, time.UTC), "terbit", "disetujui")
	k := &entity.Kwitansi{
		TahunAnggaran: 2099, KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02",
		NamaSubKegiatan: "Sub Snapshot", NoBKU: "BKU-77",
		TanggalBKU: func() *time.Time { v := time.Date(2098, 1, 5, 0, 0, 0, 0, time.UTC); return &v }(),
		JumlahUang: 250000, Sisa: 250000, JumlahDibayarkan: 250000, Status: "disetujui_pa",
	}
	require.NoError(t, kwitansiRepo.Create(ctx, k, []int64{r1.ID}))

	_, _ = buat(pegawaiID, 2099, time.Date(2099, 12, 20, 0, 0, 0, 0, time.UTC), "batal", "disetujui")
	_, _ = buat(pegawaiID, 2099, time.Date(2099, 12, 21, 0, 0, 0, 0, time.UTC), "terbit", "draft")
	_, _ = buat(pegawaiID, 2098, time.Date(2098, 1, 2, 0, 0, 0, 0, time.UTC), "terbit", "disetujui")

	// Default: batal tampil, pending (draft) tidak tampil, tahun 2098 tidak ikut.
	rows, err := keuanganRepo.FindRekapRincianBiaya(ctx, 2099, true, false)
	require.NoError(t, err)
	require.Len(t, rows, 4) // 2 item sp1 + 2 item sp2
	require.Equal(t, sp1.ID, rows[0].SPPDID)
	require.Equal(t, "Tiket", rows[0].UraianBiaya)
	require.Equal(t, "Snapshot Pegawai", rows[0].PegawaiNama)
	require.Equal(t, "Satuan Snapshot", rows[0].SatuanKerja)
	require.Equal(t, "BKU-77", rows[0].NoBKU)
	require.NotNil(t, rows[0].TanggalLunas)
	require.Equal(t, "disetujui_pa", rows[0].StatusKwitansi)
	require.Equal(t, "batal", rows[2].StatusSPPD)

	tanpaBatal, err := keuanganRepo.FindRekapRincianBiaya(ctx, 2099, false, false)
	require.NoError(t, err)
	require.Len(t, tanpaBatal, 2)

	denganPending, err := keuanganRepo.FindRekapRincianBiaya(ctx, 2099, true, true)
	require.NoError(t, err)
	require.Len(t, denganPending, 6) // 4 + 2 item sp3
}

func TestLaporanKeuanganRepository_FindBukuPengeluaranSPD(t *testing.T) {
	pegawaiID, _, _ := setupPengajuanCutiForeignKey(t)
	ctx := context.Background()
	if _, err := testDB.Exec(ctx, `INSERT INTO jenis_surat (kode, nama_label, mode_penomoran, nomor_awal) VALUES ('sppd','SPPD','auto',1) ON CONFLICT (kode) DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	var jenisID int64
	require.NoError(t, testDB.QueryRow(ctx, `SELECT id FROM jenis_surat WHERE kode='sppd'`).Scan(&jenisID))
	const tahunSPD = 2096
	const tahunBKU = 2097
	sppdRepo := NewSppdRepository(testDB)
	rincianRepo := NewRincianBiayaRepository(testDB)
	kwitansiRepo := NewKwitansiRepository(testDB)
	repo := NewLaporanKeuanganRepository(testDB)

	buat := func(nama string, urut int, tanggal time.Time) (*entity.Sppd, *entity.SppdRincianBiaya) {
		sp := &entity.Sppd{
			PegawaiID: pegawaiID, TahunSurat: tahunSPD, TanggalDikeluarkan: tanggal,
			TanggalBerangkat: tanggal, TanggalKembali: tanggal, LamaHari: 1,
			PegawaiNama: nama, PegawaiLabelIdentitas: "NIP",
			PegawaiNomorIdentitas: fmt.Sprintf("1990010120200110%02d", urut),
			Perihal:               "Perjalanan", KodeKlasifikasi: "800.1", KodeInstansi: "DISPAR",
			KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02", NamaSubKegiatan: "Sub Buku",
			Status: "draft", Pengikut: []entity.SppdPengikut{},
		}
		require.NoError(t, sppdRepo.Create(ctx, sp))
		var nsID int64
		require.NoError(t, testDB.QueryRow(ctx, `
			INSERT INTO nomor_surat (
				jenis_id, tahun, nomor_urut, kode_klasifikasi, kode_instansi, nomor_lengkap,
				tanggal_surat, perihal, source_type, source_id, status
			) VALUES ($1,$2,$3,'800.1','DISPAR',$4,$5,'Perjalanan','sppd',$6,'terbit')
			RETURNING id
		`, jenisID, tahunSPD, urut, fmt.Sprintf("800.1/%04d/DISPAR/%d", urut, tahunSPD), tanggal, sp.ID).Scan(&nsID))
		_, err := testDB.Exec(ctx, `UPDATE sppd SET nomor_surat_id=$2 WHERE id=$1`, sp.ID, nsID)
		require.NoError(t, err)
		r := &entity.SppdRincianBiaya{
			SPPDID: sp.ID, TanggalLampiran: tanggal, Status: "draft",
			PALabel: "Pengguna Anggaran",
			Items: []entity.SppdRincianBiayaItem{
				{UraianBiaya: "Biaya", Qty: 1, Satuan: "paket", TarifSatuan: 100000},
			},
		}
		require.NoError(t, rincianRepo.Save(ctx, r))
		require.NoError(t, rincianRepo.UpdateStatus(ctx, r.ID, "disetujui", "", 1))
		return sp, r
	}

	d := time.Date(tahunSPD, 12, 20, 0, 0, 0, 0, time.UTC)
	_, r1 := buat("Pegawai Satu", 1, d)
	_, r2 := buat("Pegawai Dua", 2, d.AddDate(0, 0, 1))
	_, r3 := buat("Pegawai Tiga", 3, d.AddDate(0, 0, 2))
	_, r4 := buat("Pegawai Empat", 4, d.AddDate(0, 0, 3))

	tglBKU := time.Date(tahunBKU, 1, 5, 0, 0, 0, 0, time.UTC)
	kLunas := &entity.Kwitansi{
		TahunAnggaran: tahunSPD, KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02",
		NamaSubKegiatan: "Sub Buku", JumlahUang: 300000, PPN: 30000, Sisa: 270000,
		PPh: 1500, JumlahDibayarkan: 268500, Status: "disetujui_pa",
	}
	require.NoError(t, kwitansiRepo.Create(ctx, kLunas, []int64{r1.ID, r2.ID, r3.ID}))
	require.NoError(t, kwitansiRepo.Lunaskan(ctx, kLunas.ID, "BKU-1", tglBKU, tglBKU, 1))

	kBatal := &entity.Kwitansi{
		TahunAnggaran: tahunSPD, KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02",
		NamaSubKegiatan: "Sub Buku", JumlahUang: 100000, Sisa: 100000,
		JumlahDibayarkan: 100000, Status: "disetujui_pa",
	}
	require.NoError(t, kwitansiRepo.Create(ctx, kBatal, []int64{r4.ID}))
	require.NoError(t, kwitansiRepo.Lunaskan(ctx, kBatal.ID, "BKU-2", tglBKU.AddDate(0, 0, 1), tglBKU.AddDate(0, 0, 1), 1))
	require.NoError(t, kwitansiRepo.Cancel(ctx, kBatal.ID, "Batal", 1))

	rows, err := repo.FindBukuPengeluaranSPD(ctx, tahunBKU, false)
	require.NoError(t, err)
	require.Len(t, rows, 1, "satu kwitansi = satu baris meski menutup 3 SPPD")
	row := rows[0]
	require.Equal(t, kLunas.ID, row.KwitansiID)
	require.Equal(t, tahunSPD, row.TahunAnggaran)
	require.Equal(t, "BKU-1", row.NoBKU)
	require.Equal(t, "0001, 0002, 0003", row.NoSPPDTerkait)
	require.Contains(t, row.NomorSPPDTerkait, "800.1/0001/DISPAR/2096")
	require.Contains(t, row.PegawaiNIP, "Pegawai Satu")
	require.Equal(t, int64(300000), row.JumlahUang)
	require.Equal(t, int64(30000), row.PPN)

	denganBatal, err := repo.FindBukuPengeluaranSPD(ctx, tahunBKU, true)
	require.NoError(t, err)
	require.Len(t, denganBatal, 2)
	require.Equal(t, "batal", denganBatal[1].Status)
}
