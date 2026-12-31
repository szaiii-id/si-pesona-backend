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
	urut := 1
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
			NomorUrut:          &urut,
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
	for _, sheet := range parsed.GetSheetList() {
		for i, want := range sppdHeaders {
			cell, _ := excelize.CoordinatesToCellName(i+1, 3)
			got, err := parsed.GetCellValue(sheet, cell)
			require.NoError(t, err)
			require.Equal(t, want, got, "sheet %s kolom %d", sheet, i+1)
		}
	}

	// Januari: tanggal perjalanan teks dengan format "@".
	feb, err := parsed.GetCellValue("Januari", "D4")
	require.NoError(t, err)
	require.Equal(t, "19-20", feb)
	styleID, err := parsed.GetCellStyle("Januari", "D4")
	require.NoError(t, err)
	style, err := parsed.GetStyle(styleID)
	require.NoError(t, err)
	require.NotNil(t, style.CustomNumFmt)
	require.Equal(t, "@", *style.CustomNumFmt)

	// Sanitasi formula.
	perihal, err := parsed.GetCellValue("Januari", "B4")
	require.NoError(t, err)
	require.Equal(t, "'=Perjalanan Dinas", perihal)
	nama, err := parsed.GetCellValue("Februari", "E4")
	require.NoError(t, err)
	require.Equal(t, "'-Pegawai Dua", nama)

	// Baris batal abu-abu redup dan ditandai [BATAL].
	keterangan, err := parsed.GetCellValue("Februari", "F4")
	require.NoError(t, err)
	require.Contains(t, keterangan, "[BATAL]")
	batalStyleID, err := parsed.GetCellStyle("Februari", "B4")
	require.NoError(t, err)
	batalStyle, err := parsed.GetStyle(batalStyleID)
	require.NoError(t, err)
	require.NotNil(t, batalStyle.Fill)
	require.Equal(t, []string{"D9D9D9"}, batalStyle.Fill.Color)
}
