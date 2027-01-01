package excel

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestSanitizeExcelString(t *testing.T) {
	cases := map[string]string{
		"=SUM(A1:A2)": "'=SUM(A1:A2)",
		"+cmd":        "'+cmd",
		"-1+2":        "'-1+2",
		"@SUM":        "'@SUM",
		"\tfoo":       "'\tfoo",
		"\rfoo":       "'\rfoo",
		"Teks biasa":  "Teks biasa",
		"":            "",
	}
	for input, want := range cases {
		require.Equal(t, want, SanitizeExcelString(input))
	}
}

func TestFormatRentangTanggalPerjalanan(t *testing.T) {
	d := func(y int, m time.Month, day int) time.Time {
		return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
	}
	require.Equal(t, "19", FormatRentangTanggalPerjalanan(d(2026, 10, 19), d(2026, 10, 19)))
	require.Equal(t, "19-20", FormatRentangTanggalPerjalanan(d(2026, 10, 19), d(2026, 10, 20)))
	require.Equal(t, "30 Okt - 2 Nov", FormatRentangTanggalPerjalanan(d(2026, 10, 30), d(2026, 11, 2)))
	require.Equal(t, "30 Des 2026 - 2 Jan 2027", FormatRentangTanggalPerjalanan(d(2026, 12, 30), d(2027, 1, 2)))
}

func TestBuildNomorSuratExportFilePerBuku(t *testing.T) {
	tahun := 2026
	u1, u2 := 101, 102
	rows := []*entity.NomorSurat{
		{
			ID: 1, Tahun: tahun, NomorUrut: &u1, NomorLengkap: "800/1/NOTA/2026",
			TanggalSurat: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
			Perihal:      "=BAHAYA()", BidangNama: "Sekretariat", Keterangan: "Normal", Status: "terbit",
		},
		{
			ID: 2, Tahun: tahun, NomorUrut: &u2, NomorLengkap: "800/2/NOTA/2026",
			TanggalSurat: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC),
			Perihal:      "Kegiatan", BidangNama: "Pemasaran", Keterangan: "Dibatalkan", Status: "batal",
		},
	}
	books := map[string]struct {
		file   string
		header []string
	}{
		"nota_dinas":   {"Nota_Dinas_2026.xlsx", []string{"NO NOTA DINAS", "PERIHAL", "BIDANG (DIVISI)", "KETERANGAN"}},
		"surat_keluar": {"Surat_Keluar_2026.xlsx", []string{"TANGGAL", "KODE KLASIFIKASI", "NO SURAT KELUAR", "PERIHAL", "BIDANG", "KETERANGAN"}},
		"sk":           {"SK_2026.xlsx", []string{"NO SK", "PERIHAL", "BIDANG", "KETERANGAN"}},
		"order":        {"Order_2026.xlsx", []string{"NO ORDER", "PERIHAL", "BIDANG", "KETERANGAN"}},
	}
	for kode, want := range books {
		t.Run(kode, func(t *testing.T) {
			f, err := BuildNomorSuratExportFile(kode, tahun, rows)
			require.NoError(t, err)
			buf, err := f.WriteToBuffer()
			require.NoError(t, err)
			_ = f.Close()
			require.Equal(t, want.file, NomorSuratExportFilename(kode, tahun))

			parsed, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
			require.NoError(t, err)
			defer parsed.Close()
			require.Len(t, parsed.GetSheetList(), 12)
			require.Equal(t, "Januari", parsed.GetSheetList()[0])
			for i, h := range want.header {
				cell, _ := excelize.CoordinatesToCellName(i+1, 3)
				got, err := parsed.GetCellValue("Januari", cell)
				require.NoError(t, err)
				require.Equal(t, h, got, "header kolom %d", i+1)
			}
			perihalCell := "B4"
			keteranganCell := "D4"
			if kode == "surat_keluar" {
				perihalCell = "D4"
				keteranganCell = "F4"
				tanggal, err := parsed.GetCellValue("Januari", "A4")
				require.NoError(t, err)
				require.Equal(t, "15/01/2026", tanggal)
				nomor, err := parsed.GetCellValue("Januari", "C4")
				require.NoError(t, err)
				require.Equal(t, "0101", nomor)
				rawNomor, err := parsed.GetCellValue("Januari", "C4", excelize.Options{RawCellValue: true})
				require.NoError(t, err)
				require.Equal(t, "101", rawNomor)
				nomorStyleID, err := parsed.GetCellStyle("Januari", "C4")
				require.NoError(t, err)
				nomorStyle, err := parsed.GetStyle(nomorStyleID)
				require.NoError(t, err)
				require.NotNil(t, nomorStyle.CustomNumFmt)
				require.Equal(t, "0000", *nomorStyle.CustomNumFmt)
				require.Equal(t, "center", nomorStyle.Alignment.Horizontal)
				dateStyleID, err := parsed.GetCellStyle("Januari", "A4")
				require.NoError(t, err)
				dateStyle, err := parsed.GetStyle(dateStyleID)
				require.NoError(t, err)
				require.NotNil(t, dateStyle.CustomNumFmt)
				require.Equal(t, "dd/mm/yyyy", *dateStyle.CustomNumFmt)
				require.Equal(t, "center", dateStyle.Alignment.Horizontal)
				require.Equal(t, "center", dateStyle.Alignment.Vertical)
			}
			perihal, err := parsed.GetCellValue("Januari", perihalCell)
			require.NoError(t, err)
			require.Equal(t, "'=BAHAYA()", perihal)
			ket, err := parsed.GetCellValue("Februari", keteranganCell)
			require.NoError(t, err)
			require.True(t, strings.Contains(ket, "[BATAL]"), "keterangan batal harus memuat [BATAL]: %q", ket)
		})
	}
}
