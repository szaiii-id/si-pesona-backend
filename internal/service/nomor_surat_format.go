package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/entity"
)

var bukuMandiri = map[string]bool{
	"nota_dinas":   true,
	"surat_keluar": true,
	"sk":           true,
	"order":        true,
}

func isBukuMandiri(kode string) bool {
	return bukuMandiri[strings.ToLower(strings.TrimSpace(kode))]
}

func (s *nomorSuratService) getInstansi(ctx context.Context) (*entity.PengaturanInstansi, error) {
	if s.instansi == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	inst, err := s.instansi.GetEntity(ctx)
	if err != nil || inst == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	return inst, nil
}

func resolveKodeInstansi(jenis *entity.JenisSurat, inst *entity.PengaturanInstansi) string {
	if jenis != nil && jenis.KodeInstansiOverride != nil {
		if v := strings.TrimSpace(*jenis.KodeInstansiOverride); v != "" {
			return v
		}
	}
	if inst == nil {
		return ""
	}
	return strings.TrimSpace(inst.KodeInstansiSurat)
}

func resolveKodeKlasifikasi(input string, jenis *entity.JenisSurat, inst *entity.PengaturanInstansi) string {
	if v := strings.TrimSpace(input); v != "" {
		return v
	}
	if jenis != nil {
		if v := strings.TrimSpace(jenis.KodeKlasifikasiDefault); v != "" {
			return v
		}
	}
	if inst != nil {
		return strings.TrimSpace(inst.KodeKlasifikasiSurat)
	}
	return ""
}

func formatNomorSuratLengkap(ns *entity.NomorSurat, jenis *entity.JenisSurat, inst *entity.PengaturanInstansi) string {
	if ns == nil || jenis == nil || ns.NomorUrut == nil {
		return ""
	}
	template := strings.TrimSpace(jenis.FormatTemplate)
	if template == "" {
		template = "{klasifikasi}/{urut}/{instansi}/{tahun}"
	}
	urut := ""
	if ns.NomorUrut != nil {
		urut = strconv.Itoa(*ns.NomorUrut)
	}
	sisipan := ""
	if ns.NomorSisipan != nil {
		sisipan = strings.TrimSpace(*ns.NomorSisipan)
	}
	kodeKlasifikasi := strings.TrimSpace(ns.KodeKlasifikasi)
	if kodeKlasifikasi == "" {
		kodeKlasifikasi = resolveKodeKlasifikasi("", jenis, inst)
	}
	kodeInstansi := strings.TrimSpace(ns.KodeInstansi)
	if kodeInstansi == "" {
		kodeInstansi = resolveKodeInstansi(jenis, inst)
	}
	result := strings.NewReplacer(
		"{klasifikasi}", kodeKlasifikasi,
		"{urut}", urut,
		"{instansi}", kodeInstansi,
		"{tahun}", fmt.Sprintf("%d", ns.Tahun),
		"{sisipan}", sisipan,
	).Replace(template)
	// Rapikan slash ganda akibat segmen kosong.
	parts := strings.Split(result, "/")
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			clean = append(clean, p)
		}
	}
	return strings.Join(clean, "/")
}

func parseNomorTanggal(value string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("tanggal surat tidak valid")
	}
	return t, nil
}
