package repository

import (
	"context"
	"fmt"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

// LaporanKeuanganRepository menyediakan query read-only untuk laporan
// keuangan (Rekap Rincian Biaya dan Buku Pengeluaran SPD).
type LaporanKeuanganRepository interface {
	FindRekapRincianBiaya(ctx context.Context, tahun int, includeBatal, includePending bool) ([]*entity.RekapRincianBiayaRow, error)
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
