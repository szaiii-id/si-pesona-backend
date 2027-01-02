package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/nomorurut"

	"github.com/jackc/pgx/v5/pgxpool"
)

// LaporanKeuanganRepository menyediakan query read-only untuk laporan
// keuangan (Rekap Rincian Biaya dan Buku Pengeluaran SPD).
type LaporanKeuanganRepository interface {
	FindRekapRincianBiaya(ctx context.Context, tahun int, includeBatal, includePending bool) ([]*entity.RekapRincianBiayaRow, error)
	FindBukuPengeluaranSPD(ctx context.Context, tahun int, includeBatal bool) ([]*entity.BukuPengeluaranSPDRow, error)
}

type laporanKeuanganRepository struct {
	db *pgxpool.Pool
}

func NewLaporanKeuanganRepository(db *pgxpool.Pool) LaporanKeuanganRepository {
	return &laporanKeuanganRepository{db: db}
}

func (r *laporanKeuanganRepository) FindRekapRincianBiaya(
	ctx context.Context,
	tahun int,
	includeBatal, includePending bool,
) ([]*entity.RekapRincianBiayaRow, error) {
	where := []string{
		"s.deleted_at IS NULL",
		"s.status <> 'draft'",
		"s.tahun_surat = $1",
	}
	if !includeBatal {
		where = append(where, "s.status <> 'batal'", "COALESCE(k.status, '') <> 'batal'")
	}
	if !includePending {
		where = append(where, "r.status IN ('disetujui', 'lunas')")
	}

	query := fmt.Sprintf(`
		SELECT
			s.id, r.id, i.id, s.tanggal_dikeluarkan,
			n.nomor_urut, COALESCE(n.nomor_lengkap, ''),
			COALESCE(s.pegawai_nama, ''),
			COALESCE(s.pegawai_nomor_identitas, ''),
			COALESCE(s.pegawai_satuan_kerja, ''),
			COALESCE(NULLIF(BTRIM(s.kode_rekening), ''), k.kode_rekening, ''),
			COALESCE(NULLIF(BTRIM(s.kode_sub_kegiatan), ''), k.kode_sub_kegiatan, ''),
			COALESCE(NULLIF(BTRIM(s.nama_sub_kegiatan), ''), k.nama_sub_kegiatan, ''),
			i.uraian_biaya, i.qty::float8, COALESCE(i.satuan, ''),
			i.tarif_satuan, i.jumlah, i.nilai_bukti_riil,
			s.status, r.status,
			COALESCE(k.no_bku, ''),
			COALESCE(k.tanggal_bku, k.tanggal_lunas),
			COALESCE(k.status, '')
		FROM sppd s
		JOIN sppd_rincian_biaya r ON r.sppd_id = s.id
		JOIN sppd_rincian_biaya_item i ON i.rincian_biaya_id = r.id
		LEFT JOIN nomor_surat n ON n.id = s.nomor_surat_id AND n.deleted_at IS NULL
		LEFT JOIN kwitansi k ON k.id = r.kwitansi_id AND k.deleted_at IS NULL
		WHERE %s
		ORDER BY s.tanggal_dikeluarkan ASC, s.id ASC, r.id ASC, i.urutan ASC, i.id ASC
	`, joinWithAnd(where))

	rows, err := r.db.Query(ctx, query, tahun)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.RekapRincianBiayaRow, 0)
	for rows.Next() {
		var row entity.RekapRincianBiayaRow
		if err := rows.Scan(
			&row.SPPDID, &row.RincianID, &row.ItemID, &row.TanggalSPPD,
			&row.NomorUrut, &row.NomorSPPD,
			&row.PegawaiNama, &row.PegawaiNomorIdentitas, &row.SatuanKerja,
			&row.KodeRekening, &row.KodeSubKegiatan, &row.NamaSubKegiatan,
			&row.UraianBiaya, &row.Qty, &row.Satuan,
			&row.TarifSatuan, &row.Jumlah, &row.NilaiBuktiRiil,
			&row.StatusSPPD, &row.StatusRincian,
			&row.NoBKU, &row.TanggalLunas, &row.StatusKwitansi,
		); err != nil {
			return nil, err
		}
		list = append(list, &row)
	}
	return list, rows.Err()
}

func joinWithAnd(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " AND "
		}
		out += p
	}
	return out
}

func (r *laporanKeuanganRepository) FindBukuPengeluaranSPD(
	ctx context.Context,
	tahun int,
	includeBatal bool,
) ([]*entity.BukuPengeluaranSPDRow, error) {
	statusFilter := "k.status = 'lunas'"
	if includeBatal {
		statusFilter = "k.status IN ('lunas', 'batal')"
	}
	query := fmt.Sprintf(`
		SELECT
			k.id,
			COALESCE(k.tanggal_bku, k.tanggal_lunas),
			COALESCE(k.no_bku, ''),
			k.tahun_anggaran,
			COALESCE(k.kode_rekening, ''),
			COALESCE(k.kode_sub_kegiatan, ''),
			COALESCE(k.nama_sub_kegiatan, ''),
			COALESCE(k.keperluan, ''),
			COALESCE(k.penerima_nama, ''),
			COALESCE(k.penerima_label_identitas, 'NIP'),
			COALESCE(k.penerima_nomor_identitas, ''),
			k.jumlah_uang, k.ppn, k.pph, k.jumlah_dibayarkan,
			k.status,
			r.id, s.id, n.nomor_urut, COALESCE(n.nomor_lengkap, ''),
			COALESCE(s.pegawai_nama, ''), COALESCE(s.pegawai_nomor_identitas, '')
		FROM kwitansi k
		LEFT JOIN sppd_rincian_biaya r ON r.kwitansi_id = k.id
		LEFT JOIN sppd s ON s.id = r.sppd_id AND s.deleted_at IS NULL
		LEFT JOIN nomor_surat n ON n.id = s.nomor_surat_id AND n.deleted_at IS NULL
		WHERE k.deleted_at IS NULL
		  AND %s
		  AND COALESCE(k.tanggal_bku, k.tanggal_lunas) IS NOT NULL
		  AND EXTRACT(YEAR FROM COALESCE(k.tanggal_bku, k.tanggal_lunas))::int = $1
		ORDER BY k.id ASC, s.id ASC, r.id ASC
	`, statusFilter)
	rows, err := r.db.Query(ctx, query, tahun)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*entity.BukuPengeluaranSPDRow, 0)
	var cur *entity.BukuPengeluaranSPDRow
	var curPenerimaNama, curPenerimaIdentitas string
	var curNoSPPD []string
	var curNomorSPPD []string
	var curPegawai []string
	seenSPPD := map[int64]bool{}
	seenPegawai := map[string]bool{}

	appendCurrent := func() {
		if cur == nil {
			return
		}
		cur.NoSPPDTerkait = strings.Join(curNoSPPD, ", ")
		cur.NomorSPPDTerkait = strings.Join(curNomorSPPD, ", ")
		if len(curPegawai) > 0 {
			cur.PegawaiNIP = strings.Join(curPegawai, ", ")
		} else if strings.TrimSpace(curPenerimaNama) != "" {
			label := strings.TrimSpace(curPenerimaNama)
			if id := strings.TrimSpace(curPenerimaIdentitas); id != "" {
				label += " (" + id + ")"
			}
			cur.PegawaiNIP = label
		}
		out = append(out, cur)
	}

	for rows.Next() {
		var (
			kid                                         int64
			tanggalBKU                                  *time.Time
			noBKU, kodeRek, kodeSub, namaSub, keperluan string
			penerimaNama, penerimaLabel, penerimaID     string
			tahunAnggaran                               int
			jumlahUang, ppn, pph, jumlahDibayarkan      int64
			status                                      string
			rincianID, sppdID                           *int64
			nomorUrut                                   *int
			nomorLengkap, pegawaiNama, pegawaiIdent     string
		)
		if err := rows.Scan(
			&kid, &tanggalBKU, &noBKU, &tahunAnggaran,
			&kodeRek, &kodeSub, &namaSub, &keperluan,
			&penerimaNama, &penerimaLabel, &penerimaID,
			&jumlahUang, &ppn, &pph, &jumlahDibayarkan, &status,
			&rincianID, &sppdID, &nomorUrut, &nomorLengkap,
			&pegawaiNama, &pegawaiIdent,
		); err != nil {
			return nil, err
		}
		var tgl time.Time
		if tanggalBKU != nil {
			tgl = *tanggalBKU
		}
		if cur == nil || cur.KwitansiID != kid {
			appendCurrent()
			cur = &entity.BukuPengeluaranSPDRow{
				KwitansiID: kid, TanggalBKU: tgl, NoBKU: noBKU,
				NoKwitansi:    fmt.Sprintf("KW-%06d", kid),
				TahunAnggaran: tahunAnggaran, KodeRekening: kodeRek,
				KodeSubKegiatan: kodeSub, NamaSubKegiatan: namaSub,
				Keperluan: keperluan, Penerima: penerimaNama,
				JumlahUang: jumlahUang, PPN: ppn, PPh: pph,
				JumlahDibayarkan: jumlahDibayarkan, Status: status,
			}
			curPenerimaNama, curPenerimaIdentitas = penerimaNama, penerimaID
			curNoSPPD, curNomorSPPD, curPegawai = nil, nil, nil
			seenSPPD = map[int64]bool{}
			seenPegawai = map[string]bool{}
		}
		if sppdID != nil && !seenSPPD[*sppdID] {
			seenSPPD[*sppdID] = true
			no := strconv.FormatInt(*sppdID, 10)
			if nomorUrut != nil {
				no = nomorurut.Format(*nomorUrut)
			}
			curNoSPPD = append(curNoSPPD, no)
			if strings.TrimSpace(nomorLengkap) != "" {
				curNomorSPPD = append(curNomorSPPD, strings.TrimSpace(nomorLengkap))
			} else {
				curNomorSPPD = append(curNomorSPPD, no)
			}
			label := strings.TrimSpace(pegawaiNama)
			if id := strings.TrimSpace(pegawaiIdent); id != "" {
				if label != "" {
					label += " (" + id + ")"
				} else {
					label = id
				}
			}
			if label != "" && !seenPegawai[label] {
				seenPegawai[label] = true
				curPegawai = append(curPegawai, label)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	appendCurrent()
	return out, nil
}
