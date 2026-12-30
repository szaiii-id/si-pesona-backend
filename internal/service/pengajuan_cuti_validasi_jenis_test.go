package service

import (
	"testing"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

func TestValidasiLampiranCreatePerJenis(t *testing.T) {
	svc := &pengajuanCutiService{}
	pdf := []byte("%PDF-1.4\ncontoh surat keterangan dokter\n")
	sakit := cuti.CariRule("SAKIT")

	if err := svc.validasiLampiranCreate(sakit, nil); err == nil {
		t.Fatal("SAKIT tanpa lampiran harus ditolak")
	}
	if err := svc.validasiLampiranCreate(sakit, []dto.LampiranUpload{{
		Kategori: "surat_keterangan", NamaAsli: "surat.pdf", Data: pdf,
	}}); err != nil {
		t.Fatalf("SAKIT dengan lampiran valid harus lolos: %v", err)
	}
	if err := svc.validasiLampiranCreate(sakit, []dto.LampiranUpload{{
		Kategori: "bukti_pendukung", NamaAsli: "bukti.pdf", Data: pdf,
	}}); err == nil {
		t.Fatal("kategori lampiran salah harus ditolak")
	}
	if err := svc.validasiLampiranCreate(sakit, []dto.LampiranUpload{{
		Kategori: "surat_keterangan", NamaAsli: "surat.exe", Data: pdf,
	}}); err == nil {
		t.Fatal("ekstensi tidak diizinkan harus ditolak")
	}

	alasan := cuti.CariRule("ALASAN_PENTING")
	if err := svc.validasiLampiranCreate(alasan, nil); err != nil {
		t.Fatalf("ALASAN_PENTING tanpa bukti harus tetap valid: %v", err)
	}
	cltn := cuti.CariRule("LUAR_TANGGUNGAN")
	if err := svc.validasiLampiranCreate(cltn, nil); err != nil {
		t.Fatalf("CLTN tanpa lampiran opsional harus valid: %v", err)
	}
}

func TestValidasiFormatLampiran(t *testing.T) {
	pdf := []byte("%PDF-1.4\ncontoh")
	if _, _, mime, ext, err := validateLampiranUpload("surat_keterangan", "surat.pdf", pdf); err != nil || mime != "application/pdf" || ext != ".pdf" {
		t.Fatalf("PDF valid gagal: mime=%s ext=%s err=%v", mime, ext, err)
	}
	if _, _, _, _, err := validateLampiranUpload("surat_keterangan", "surat.pdf", []byte("bukan pdf")); err == nil {
		t.Fatal("PDF palsu harus ditolak")
	}
	big := make([]byte, MaxLampiranSize+1)
	copy(big, pdf)
	if _, _, _, _, err := validateLampiranUpload("surat_keterangan", "besar.pdf", big); err == nil {
		t.Fatal("file > 5 MB harus ditolak")
	}
	if _, _, _, _, err := validateLampiranUpload("kategori_aneh", "surat.pdf", pdf); err == nil {
		t.Fatal("kategori tidak dikenal harus ditolak")
	}
}

func TestFormatDurasiSnapshotDanRegistry(t *testing.T) {
	p := &entity.PengajuanCuti{JumlahHariKerja: 3}
	nilai, satuan, label := effectiveDurasiSnapshot(p)
	if nilai != 3 || satuan != "hari_kerja" || label != "3 (TIGA) HARI KERJA" {
		t.Fatalf("snapshot legacy = %d %s %q", nilai, satuan, label)
	}
	p.DurasiNilai = 3
	p.SatuanDurasi = "bulan"
	nilai, satuan, label = effectiveDurasiSnapshot(p)
	if nilai != 3 || satuan != "bulan" || label != "3 (TIGA) BULAN" {
		t.Fatalf("snapshot bulan = %d %s %q", nilai, satuan, label)
	}
}
