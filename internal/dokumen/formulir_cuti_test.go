package dokumen

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

var (
	formulirTrRe = regexp.MustCompile(`(?s)<w:tr>(.*?)</w:tr>`)
	formulirTcRe = regexp.MustCompile(`(?s)<w:tc>(.*?)</w:tc>`)
	formulirTRe  = regexp.MustCompile(`<w:t(?:\s[^>]*)?>([^<]*)</w:t>`)
)

func formulirRows(xml string) [][]string {
	trs := formulirTrRe.FindAllStringSubmatch(xml, -1)
	rows := make([][]string, 0, len(trs))
	for _, tr := range trs {
		tcs := formulirTcRe.FindAllStringSubmatch(tr[1], -1)
		row := make([]string, 0, len(tcs))
		for _, tc := range tcs {
			var text strings.Builder
			for _, m := range formulirTRe.FindAllStringSubmatch(tc[1], -1) {
				text.WriteString(html.UnescapeString(m[1]))
			}
			row = append(row, strings.TrimSpace(text.String()))
		}
		rows = append(rows, row)
	}
	return rows
}

func formulirSectionRows(rows [][]string, start, stop string) [][]string {
	var out [][]string
	in := false
	for _, row := range rows {
		joined := strings.Join(row, " | ")
		if !in {
			if strings.Contains(joined, start) {
				in = true
			}
			continue
		}
		if strings.Contains(joined, stop) {
			break
		}
		hasText := false
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				hasText = true
				break
			}
		}
		if hasText {
			out = append(out, row)
		}
	}
	return out
}

func formulirLabelCanonical() []string {
	return []string{
		"1. Cuti Tahunan",
		"2. Cuti Besar",
		"3. Cuti Sakit",
		"4. Cuti Melahirkan",
		"5. Cuti Karena Alasan Penting",
		"6. Cuti Di Luar Tanggungan Negara",
	}
}

func TestDataDokumenUntukTestCanonical(t *testing.T) {
	canonical := jenisCutiCanonical()
	require.Len(t, canonical, 6)
	for _, tc := range canonical {
		data := dataDokumenUntukTest(tc.Kode, tc.Nama, 3, "hari_kerja", nil)
		require.Len(t, data.JenisCutiList, 6)
		require.Equal(t, tc.ID, data.JenisCuti.ID)
		require.Equal(t, tc.Kode, data.JenisCuti.Kode)
		require.Equal(t, tc.Nama, data.JenisCuti.Nama)
		require.Equal(t, tc.ID, data.Pengajuan.JenisCutiID)
		for i, want := range canonical {
			got := data.JenisCutiList[i]
			require.Equal(t, want.ID, got.ID)
			require.Equal(t, want.Kode, got.Kode)
			require.Equal(t, want.Nama, got.Nama)
		}
	}
}

func TestRenderFormulir_JenisCutiCanonicalTepatSatuCentang(t *testing.T) {
	instansi := instansiTest()
	expectedLabels := formulirLabelCanonical()
	canonical := jenisCutiCanonical()
	catatanKanan := map[string]string{
		"BESAR":           "Masa kerja ≥ 5 th",
		"SAKIT":           "Ada SK dokter",
		"MELAHIRKAN":      "Anak ke-1/2/3",
		"ALASAN_PENTING":  "Maks. 1 bulan",
		"LUAR_TANGGUNGAN": "SK PPK & BKN",
	}

	for selectedIdx, tc := range canonical {
		t.Run(tc.Kode, func(t *testing.T) {
			data := dataDokumenUntukTest(tc.Kode, tc.Nama, 3, "hari_kerja", nil)
			form, err := RenderFormulir(data, instansi)
			require.NoError(t, err)
			xml := extractDocumentXML(t, form)
			rows := formulirRows(xml)

			// Bagian II: semua label canonical unik & berurutan, tepat satu centang.
			bagianII := formulirSectionRows(rows, "JENIS CUTI YANG DIAMBIL", "ALASAN CUTI")
			var labels []string
			centang := 0
			centangLabel := ""
			for _, row := range bagianII {
				require.Len(t, row, 4)
				for i := 0; i+1 < len(row); i += 2 {
					label := strings.TrimSpace(row[i])
					mark := strings.TrimSpace(row[i+1])
					if label != "" {
						labels = append(labels, label)
					}
					if mark == "✓" {
						centang++
						centangLabel = label
					}
				}
			}
			require.Equal(t, expectedLabels, labels)
			require.Equal(t, 1, centang, "harus tepat satu kotak tercentang")
			require.Equal(t, expectedLabels[selectedIdx], centangLabel)
			require.Equal(t, 1, strings.Count(xml, "✓"))

			// Bagian V: semua label canonical muncul tepat satu kali.
			bagianV := formulirSectionRows(rows, "CATATAN CUTI **", "ALAMAT SELAMA")
			var vText strings.Builder
			for _, row := range bagianV {
				for _, cell := range row {
					vText.WriteString(cell)
					vText.WriteString("\n")
				}
			}
			v := vText.String()
			for _, label := range expectedLabels {
				require.Equal(t, 1, strings.Count(v, label), "label %q harus muncul tepat 1x di Bagian V", label)
			}
			require.NotContains(t, v, "3. Cuti Tahunan")

			if tc.Kode == "TAHUNAN" {
				require.Contains(t, v, "Tahun")
				require.Contains(t, v, "Sisa")
				require.Contains(t, v, "Keterangan")
				require.Contains(t, v, "N – 2")
				require.Contains(t, v, "N – 1")
				require.Contains(t, v, "12 + 0 + 0 - 3 = 9")
				require.Contains(t, v, "Catatan : Cuti Tahunan 12 (DUA BELAS) hari kerja / Tahun")
			} else {
				require.NotContains(t, v, "Catatan : Cuti Tahunan")
				catatan := catatanKanan[tc.Kode]
				require.Equal(t, 1, strings.Count(v, catatan))
				foundRow := false
				for _, row := range bagianV {
					joined := strings.Join(row, " | ")
					if strings.Contains(joined, expectedLabels[selectedIdx]) && strings.Contains(joined, catatan) {
						foundRow = true
					}
				}
				require.True(t, foundRow, "catatan %q harus berada di baris label %q", catatan, expectedLabels[selectedIdx])
			}
		})
	}
}

func TestRenderFormulir_InputDuplikatTetapSatuCentang(t *testing.T) {
	instansi := instansiTest()
	data := dataDokumenUntukTest("TAHUNAN", "Cuti Tahunan", 3, "hari_kerja", nil)
	dup := &entity.JenisCuti{ID: 7, Kode: " TAHUNAN ", Nama: "Cuti Tahunan"}
	data.JenisCutiList = append(data.JenisCutiList, dup)
	data.JenisCuti = dup
	data.Pengajuan.JenisCutiID = dup.ID

	form, err := RenderFormulir(data, instansi)
	require.NoError(t, err)
	xml := extractDocumentXML(t, form)
	rows := formulirRows(xml)
	bagianII := formulirSectionRows(rows, "JENIS CUTI YANG DIAMBIL", "ALASAN CUTI")
	var labels []string
	for _, row := range bagianII {
		for i := 0; i+1 < len(row); i += 2 {
			if label := strings.TrimSpace(row[i]); label != "" {
				labels = append(labels, label)
			}
		}
	}
	require.Equal(t, formulirLabelCanonical(), labels)
	require.Equal(t, 1, strings.Count(xml, "✓"))
	centangLabel := ""
	for _, row := range bagianII {
		for i := 0; i+1 < len(row); i += 2 {
			if strings.TrimSpace(row[i+1]) == "✓" {
				centangLabel = strings.TrimSpace(row[i])
			}
		}
	}
	require.Equal(t, "1. Cuti Tahunan", centangLabel)

	bagianV := formulirSectionRows(rows, "CATATAN CUTI **", "ALAMAT SELAMA")
	var vText strings.Builder
	for _, row := range bagianV {
		for _, cell := range row {
			vText.WriteString(cell)
			vText.WriteString("\n")
		}
	}
	v := vText.String()
	for _, label := range formulirLabelCanonical() {
		require.Equal(t, 1, strings.Count(v, label))
	}
	require.NotContains(t, v, "3. Cuti Tahunan")
}

func TestRenderFormulir_JenisCutiKetujuhKustomDitampilkan(t *testing.T) {
	instansi := instansiTest()
	data := dataDokumenUntukTest("TAHUNAN", "Cuti Tahunan", 3, "hari_kerja", nil)
	custom := &entity.JenisCuti{ID: 7, Kode: "CUTI_KHUSUS", Nama: "Cuti Khusus"}
	data.JenisCutiList = append(data.JenisCutiList, custom)
	data.JenisCuti = custom
	data.Pengajuan.JenisCutiID = custom.ID

	form, err := RenderFormulir(data, instansi)
	require.NoError(t, err)
	xml := extractDocumentXML(t, form)
	require.Contains(t, xml, "7. Cuti Khusus")
	require.Equal(t, 1, strings.Count(xml, "✓"))
	require.Contains(t, xml, "Catatan : -")
	require.NotContains(t, xml, "Catatan : Cuti Tahunan")
	require.NotContains(t, xml, "3. Cuti Tahunan")

	rows := formulirRows(xml)
	bagianV := formulirSectionRows(rows, "CATATAN CUTI **", "ALAMAT SELAMA")
	var vText strings.Builder
	for _, row := range bagianV {
		for _, cell := range row {
			vText.WriteString(cell)
			vText.WriteString("\n")
		}
	}
	require.Contains(t, vText.String(), "7. Cuti Khusus")
}

func TestRenderFormulir_NIPKonsistenFormat(t *testing.T) {
	instansi := instansiTest()
	data := dataDokumenUntukTest("TAHUNAN", "Cuti Tahunan", 3, "hari_kerja", nil)
	form, err := RenderFormulir(data, instansi)
	require.NoError(t, err)
	xml := extractDocumentXML(t, form)

	for _, raw := range []string{
		"198506082024211010",
		"197203121993031005",
		"197608131999032004",
		"196812251998031004",
	} {
		require.NotContains(t, xml, "NIP "+raw)
		require.NotContains(t, xml, "NIP. "+raw)
	}
	for _, want := range []string{
		"NIP. 19850608 202421 1 010",
		"NIP. 19720312 199303 1 005",
		"NIP. 19760813 199903 2 004",
		"NIP. 19681225 199803 1 004",
	} {
		require.Contains(t, xml, want)
	}
}
