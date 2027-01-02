package repository

import (
	"context"
	"errors"
	"strings"

	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/nomorurut"

	"github.com/jackc/pgx/v5"
)

func (r *pengajuanCutiRepository) SubmitDraft(ctx context.Context, id, actorID int, alasan string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE pengajuan_cuti SET
			submitted_at = NOW(), submitted_by = NULLIF($2,0),
			alasan_audit = COALESCE(NULLIF(BTRIM($3), ''), alasan_audit),
			catatan_revisi = NULL, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL AND status = 'draft' AND submitted_at IS NULL
	`, id, actorID, alasan)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditDokumenTx(ctx, tx, "pengajuan_cuti", int64(id), nil, "submit_draft", actorID, alasan, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *pengajuanCutiRepository) ReturnDraft(ctx context.Context, id, actorID int, catatan string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE pengajuan_cuti SET
			submitted_at = NULL, submitted_by = NULL, catatan_revisi = $3, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL AND status = 'draft' AND submitted_at IS NOT NULL
	`, id, actorID, catatan)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditDokumenTx(ctx, tx, "pengajuan_cuti", int64(id), nil, "return_draft", actorID, catatan, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// PublishDraft mengunci nomor surat_keluar, menandai cuti aktif, dan
// menerapkan perubahan kuota dalam satu transaksi.
func (r *pengajuanCutiRepository) PublishDraft(ctx context.Context, p *entity.PengajuanCuti, quota *QuotaChange, manualNomor *int, actorID int, alasanAudit string, isBackdate, isSusulan bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var nomorID *int64
	if err := tx.QueryRow(ctx, `
		SELECT status, nomor_surat_id FROM pengajuan_cuti
		WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
	`, p.ID).Scan(&status, &nomorID); err != nil {
		return err
	}
	if status != "draft" {
		return ErrInvalidNomorSuratState
	}
	tahun := p.TanggalSurat.Year()
	jenis, err := findJenisSuratTx(ctx, tx, "surat_keluar")
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidNomorSuratState
		}
		return err
	}
	if err := lockNomorSurat(ctx, tx, jenis.Kode, tahun); err != nil {
		return err
	}
	var urut int
	if jenis.ModePenomoran == "auto" {
		urut, err = peekNextNomor(ctx, tx, jenis.ID, tahun, jenis.NomorAwal)
		if err != nil {
			return err
		}
	} else {
		if manualNomor == nil || *manualNomor < 1 {
			return ErrNomorManualWajib
		}
		urut = *manualNomor
	}
	kodeKlas := strings.TrimSpace(p.KodeKlasifikasiSurat)
	kodeInst := strings.TrimSpace(p.NamaInstansi)
	if kodeKlas == "" || kodeInst == "" {
		var defKlas, defInst string
		_ = tx.QueryRow(ctx, `
			SELECT COALESCE(BTRIM(kode_klasifikasi_surat), ''), COALESCE(BTRIM(kode_instansi_surat), '')
			FROM pengaturan_instansi WHERE id = 1
		`).Scan(&defKlas, &defInst)
		if kodeKlas == "" {
			kodeKlas = resolveKodeKlasifikasiIntegrasi(jenis, "", defKlas)
		}
		if kodeInst == "" {
			kodeInst = resolveKodeInstansiIntegrasi(jenis, defInst)
			if kodeInst == "" {
				kodeInst = strings.ToUpper(defInst)
			}
		}
	}
	nomorLengkap := formatNomorSuratIntegrasi(jenis, kodeKlas, kodeInst, nomorurut.Format(urut), tahun)
	nomorKeluar := nomorurut.Format(urut)
	var nsID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO nomor_surat (
			jenis_id, tahun, nomor_urut, kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
			perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
			source_type, source_id, status, alasan_batal, alasan_audit,
			is_backdate, is_susulan, published_at, published_by, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			'Surat Izin Cuti', '', $8, $9, '',
			'pengajuan_cuti', $10, 'terbit', '', NULLIF(BTRIM($11), ''),
			$12, $13, NOW(), NULLIF($14, 0), $14, $14
		) RETURNING id
	`, jenis.ID, tahun, urut, kodeKlas, kodeInst, nomorLengkap, p.TanggalSurat,
		p.PegawaiID, "", p.ID, alasanAudit, isBackdate, isSusulan, actorID).Scan(&nsID)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE pengajuan_cuti SET
			status = 'aktif', nomor_surat_id = $1, nomor_surat_keluar = $2,
			kode_klasifikasi_surat = $3, nama_instansi = $4, tahun_surat = $5,
			sisa_n2 = $6, sisa_n1 = $7, sisa_n = $8, carry_n2 = $9, carry_n1 = $10,
			sisa_n_rumus = $11, alasan_audit = NULLIF(BTRIM($12), ''),
			submitted_at = NULL, submitted_by = NULL,
			published_at = NOW(), published_by = NULLIF($13, 0), updated_at = NOW()
		WHERE id = $14 AND deleted_at IS NULL AND status = 'draft'
	`, nsID, nomorKeluar, kodeKlas, kodeInst, tahun,
		p.SisaN2, p.SisaN1, p.SisaN, p.CarryN2, p.CarryN1, p.SisaNRumus,
		alasanAudit, actorID, p.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if quota != nil {
		if err := applyQuotaChange(ctx, tx, *quota); err != nil {
			return err
		}
	}
	if err := insertAuditNomorSuratTx(ctx, tx, nsID, "publish", actorID, alasanAudit, map[string]any{
		"nomor_urut": urut, "is_backdate": isBackdate, "is_susulan": isSusulan,
	}); err != nil {
		return err
	}
	if isBackdate {
		if err := insertAuditNomorSuratTx(ctx, tx, nsID, "backdate_override", actorID, alasanAudit, nil); err != nil {
			return err
		}
	}
	p.NomorSuratID = &nsID
	p.NomorSuratKeluar = nomorKeluar
	p.Status = "aktif"
	p.TahunSurat = tahun
	return tx.Commit(ctx)
}

func (r *pengajuanCutiRepository) CancelActive(ctx context.Context, id, actorID int, alasan string, quota *QuotaChange) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var status string
	var nsID *int64
	if err := tx.QueryRow(ctx, `
		SELECT status, nomor_surat_id FROM pengajuan_cuti
		WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
	`, id).Scan(&status, &nsID); err != nil {
		return err
	}
	if status != "aktif" {
		return ErrInvalidNomorSuratState
	}
	if _, err := tx.Exec(ctx, `
		UPDATE pengajuan_cuti SET status = 'dibatalkan', alasan_batal = $2, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, alasan); err != nil {
		return err
	}
	if quota != nil {
		if err := applyQuotaChange(ctx, tx, *quota); err != nil {
			return err
		}
	}
	if nsID != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE nomor_surat SET status = 'batal',
				alasan_batal = CASE WHEN BTRIM(alasan_batal) = '' THEN $2 ELSE alasan_batal END,
				updated_by = COALESCE(NULLIF($3,0), updated_by), updated_at = NOW()
			WHERE id = $1 AND deleted_at IS NULL
		`, *nsID, alasan, actorID); err != nil {
			return err
		}
		if err := insertAuditNomorSuratTx(ctx, tx, *nsID, "cancel", actorID, alasan, nil); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
