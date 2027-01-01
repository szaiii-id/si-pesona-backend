package excel

import (
	"bytes"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestBuildSppdExportFile_StrukturKolomDanTeksTanggal(t *testing.T) {
	urut := 7
	urut2 := 8
	rows := []*entity.Sppd{
		{
			ID:                 1,
			NomorUrut:          &urut,
			NomorLengkap:       "000.1.2.3/100/DIS/2026",
			Perihal:            "=Perjalanan Dinas",
			TempatTujuan:       "Banjarbaru",
			TanggalDikeluarkan: time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC),
			TanggalBerangkat:   time.Date(2026, 1, 19, 0, 0, 0, 0, time.UTC),
			TanggalKembali:     time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC),
			PegawaiNama:        "Pegawai Satu",
			KeteranganLain:     "Keterangan",
			Status:             "terbit",
		},
		{
			ID:                 2,
			NomorUrut:          &urut2,
			NomorLengkap:       "000.1.2.3/101/DIS/2026",
			Perihal:            "SPPD Batal",
			TempatTujuan:       "Surabaya",
			TanggalDikeluarkan: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC),
			TanggalBerangkat:   time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC),
			TanggalKembali:     time.Date(2026, 2, 4, 0, 0, 0, 0, time.UTC),
			PegawaiNama:        "-Pegawai Dua",
			KeteranganLain:     "@Keterangan",
			Status:             "batal",
		},
	}
	f, err := BuildSppdExportFile(2026, rows)
	require.NoError(t, err)
	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	_ = f.Close()
	parsed, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	defer parsed.Close()

	require.Equal(t, []string{
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}, parsed.GetSheetList())
	expectedHeaders := []string{
		"TANGGAL", "NO SPPD", "PERIHAL", "TUJUAN",
		"TANGGAL PERJALANAN", "NAMA", "KETERANGAN",
	}
	for _, sheet := range parsed.GetSheetList() {
		title, err := parsed.GetCellValue(sheet, "A1")
		require.NoError(t, err)
		require.Equal(t, "SURAT PERINTAH PERJALANAN DINAS", title)
		merges, err := parsed.GetMergeCells(sheet)
		require.NoError(t, err)
		require.Len(t, merges, 1)
		require.Equal(t, "A1", merges[0].GetStartAxis())
		require.Equal(t, "G1", merges[0].GetEndAxis())
		for i, want := range expectedHeaders {
			cell, _ := excelize.CoordinatesToCellName(i+1, 3)
			got, err := parsed.GetCellValue(sheet, cell)
			require.NoError(t, err)
			require.Equal(t, want, got, "sheet %s kolom %d", sheet, i+1)
		}
		h3, err := parsed.GetCellValue(sheet, "H3")
		require.NoError(t, err)
		require.Empty(t, h3, "tidak boleh ada kolom ke-8")
	}

	// Januari: tanggal pembuatan SPPD, nomor urut angka, dan tanggal perjalanan lengkap.
	janA4, _ := parsed.GetCellValue("Januari", "A4")
	require.Equal(t, "20/01/2026", janA4)
	janB4, _ := parsed.GetCellValue("Januari", "B4")
	require.Equal(t, "0007", janB4)
	rawB4, _ := parsed.GetCellValue("Januari", "B4", excelize.Options{RawCellValue: true})
	require.Equal(t, "7", rawB4)
	janC4, _ := parsed.GetCellValue("Januari", "C4")
	require.Equal(t, "'=Perjalanan Dinas", janC4)
	janD4, _ := parsed.GetCellValue("Januari", "D4")
	require.Equal(t, "Banjarbaru", janD4)
	janE4, _ := parsed.GetCellValue("Januari", "E4")
	require.Equal(t, "19-20 Januari 2026", janE4)
	janF4, _ := parsed.GetCellValue("Januari", "F4")
	require.Equal(t, "Pegawai Satu", janF4)
	janG4, _ := parsed.GetCellValue("Januari", "G4")
	require.Equal(t, "Keterangan", janG4)
	require.NotContains(t, janB4, "000.1.2.3")

	// Style angka, tanggal, teks, dan perataan.
	numberStyleID, _ := parsed.GetCellStyle("Januari", "B4")
	numberStyle, err := parsed.GetStyle(numberStyleID)
	require.NoError(t, err)
	require.NotNil(t, numberStyle.CustomNumFmt)
	require.Equal(t, "0000", *numberStyle.CustomNumFmt)
	require.Equal(t, "center", numberStyle.Alignment.Horizontal)
	require.Equal(t, "center", numberStyle.Alignment.Vertical)

	dateStyleID, _ := parsed.GetCellStyle("Januari", "A4")
	dateStyle, err := parsed.GetStyle(dateStyleID)
	require.NoError(t, err)
	require.NotNil(t, dateStyle.CustomNumFmt)
	require.Equal(t, "dd/mm/yyyy", *dateStyle.CustomNumFmt)
	require.Equal(t, "center", dateStyle.Alignment.Horizontal)
	require.Equal(t, "center", dateStyle.Alignment.Vertical)

	centerStyleID, _ := parsed.GetCellStyle("Januari", "E4")
	centerStyle, err := parsed.GetStyle(centerStyleID)
	require.NoError(t, err)
	require.NotNil(t, centerStyle.CustomNumFmt)
	require.Equal(t, "@", *centerStyle.CustomNumFmt)
	require.Equal(t, "center", centerStyle.Alignment.Horizontal)
	require.Equal(t, "center", centerStyle.Alignment.Vertical)

	textStyleID, _ := parsed.GetCellStyle("Januari", "C4")
	textStyle, err := parsed.GetStyle(textStyleID)
	require.NoError(t, err)
	require.NotNil(t, textStyle.Alignment)
	require.Equal(t, "center", textStyle.Alignment.Vertical)
	require.True(t, textStyle.Alignment.WrapText)

	// Februari: batal, tetap sanitasi formula, tanggal lengkap, dan tanda [BATAL].
	febB4, _ := parsed.GetCellValue("Februari", "B4")
	require.Equal(t, "0008", febB4)
	febE4, _ := parsed.GetCellValue("Februari", "E4")
	require.Equal(t, "3-4 Februari 2026", febE4)
	febF4, _ := parsed.GetCellValue("Februari", "F4")
	require.Equal(t, "'-Pegawai Dua", febF4)
	febG4, _ := parsed.GetCellValue("Februari", "G4")
	require.Equal(t, "[BATAL] '@Keterangan", febG4)
	batalStyleID, _ := parsed.GetCellStyle("Februari", "C4")
	batalStyle, err := parsed.GetStyle(batalStyleID)
	require.NoError(t, err)
	require.NotNil(t, batalStyle.Fill)
	require.Equal(t, []string{"D9D9D9"}, batalStyle.Fill.Color)
}
