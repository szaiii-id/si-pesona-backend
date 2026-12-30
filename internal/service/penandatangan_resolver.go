package service

import (
	"context"
	"errors"
	"strings"

	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/entity"
)

const defaultPejabatAtasJabatan = "Gubernur Kalimantan Selatan / Sekretaris Daerah"

type pejabatTTD struct {
	Jabatan string
	Nama    string
	NIP     string
	Pangkat string
}

func (s *cutiCetakService) cariPejabat(ctx context.Context, satkerID int64, tingkat, excludeID int) *pejabatTTD {
	if satkerID <= 0 || tingkat <= 0 {
		return nil
	}
	p, err := s.pegawaiRepo.FindPejabatByEselon(ctx, satkerID, tingkat, excludeID)
	if err != nil || p == nil || p.ID == excludeID {
		return nil
	}
	lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, p.ID)
	if err != nil {
		lengkap = nil
	}
	jabatan := ""
	pangkat := ""
	if lengkap != nil {
		jabatan = lengkap.JabatanNama
		pangkat = lengkap.GolonganPangkat
	}
	return &pejabatTTD{
		Jabatan: strings.ToUpper(strings.TrimSpace(jabatan)),
		Nama:    strings.ToUpper(strings.TrimSpace(p.Nama)),
		NIP:     strings.TrimSpace(p.NIP),
		Pangkat: strings.TrimSpace(pangkat),
	}
}

func (s *cutiCetakService) pejabatAtasEksternal(ctx context.Context) pejabatTTD {
	jabatan := defaultPejabatAtasJabatan
	nama := ""
	nip := ""
	if s.instansi != nil {
		if instansi, err := s.instansi.GetEntity(ctx); err == nil && instansi != nil {
			if v := strings.TrimSpace(instansi.PejabatAtasJabatan); v != "" {
				jabatan = v
			}
			nama = strings.TrimSpace(instansi.PejabatAtasNama)
			nip = strings.TrimSpace(instansi.PejabatAtasNIP)
		}
	}
	return pejabatTTD{Jabatan: jabatan, Nama: nama, NIP: nip}
}

func (s *cutiCetakService) resolvePenandatangan(
	ctx context.Context,
	data *dokumen.Data,
	pegawaiLengkap *entity.PegawaiLengkap,
) error {
	if pegawaiLengkap == nil {
		return errors.New("data pegawai lengkap tidak tersedia")
	}

	// Bersihkan field penandatangan agar tidak menyisakan data lama.
	data.JabatanAtasan1, data.NamaAtasan1, data.NIPAtasan1 = "", "", ""
	data.JabatanAtasan2, data.NamaAtasan2, data.NIPAtasan2 = "", "", ""
	data.JabatanPejabatBerwenang, data.NamaPejabatBerwenang = "", ""
	data.PangkatPejabatBerwenang, data.NIPPejabatBerwenang = "", ""
	data.ParafHierarki = nil

	applicantID := pegawaiLengkap.ID
	if applicantID == 0 && data.Pegawai != nil {
		applicantID = data.Pegawai.ID
	}

	selfID, parentID, rootID, err := s.pegawaiRepo.FindSatkerHierarchy(ctx, int64(pegawaiLengkap.SatuanKerjaID))
	if err != nil {
		return err
	}
	if selfID <= 0 {
		return nil
	}

	var atasan1, atasan2, berwenang *pejabatTTD
	switch pegawaiLengkap.EselonTingkat {
	case 1: // JPT Pratama — jangan pernah menunjuk diri sendiri
		ext := s.pejabatAtasEksternal(ctx)
		atasan1 = &ext
		berwenang = &ext

	case 2: // Administrator / Sekretaris / Kabid
		atasan1 = s.cariPejabat(ctx, rootID, 1, applicantID)
		if atasan1 == nil {
			ext := s.pejabatAtasEksternal(ctx)
			atasan1 = &ext
		}
		berwenang = atasan1

	case 3: // Pengawas / Kasubbag / Kasi
		atasan1 = s.cariPejabat(ctx, parentID, 2, applicantID)
		if atasan1 == nil {
			atasan1 = s.cariPejabat(ctx, selfID, 2, applicantID)
		}
		berwenang = s.cariPejabat(ctx, rootID, 1, applicantID)
		if berwenang == nil {
			ext := s.pejabatAtasEksternal(ctx)
			berwenang = &ext
		}

	default: // Non-Eselon (atau tingkat tidak dikenal)
		atasan1 = s.cariPejabat(ctx, selfID, 3, applicantID)
		if atasan1 == nil {
			atasan1 = s.cariPejabat(ctx, selfID, 2, applicantID)
		}
		atasan2 = s.cariPejabat(ctx, parentID, 2, applicantID)
		berwenang = s.cariPejabat(ctx, rootID, 1, applicantID)
		if berwenang == nil {
			ext := s.pejabatAtasEksternal(ctx)
			berwenang = &ext
		}
	}

	// Pengaman terakhir: jangan pernah menjadikan pengaju sebagai penandatangan.
	if berwenang != nil && applicantID > 0 && data.Pegawai != nil {
		if strings.TrimSpace(berwenang.NIP) != "" &&
			strings.TrimSpace(berwenang.NIP) == strings.TrimSpace(data.Pegawai.NIP) {
			ext := s.pejabatAtasEksternal(ctx)
			berwenang = &ext
		}
	}

	if atasan1 != nil {
		data.JabatanAtasan1 = atasan1.Jabatan
		data.NamaAtasan1 = atasan1.Nama
		data.NIPAtasan1 = atasan1.NIP
	}
	if atasan2 != nil {
		data.JabatanAtasan2 = atasan2.Jabatan
		data.NamaAtasan2 = atasan2.Nama
		data.NIPAtasan2 = atasan2.NIP
	}
	if berwenang != nil {
		data.JabatanPejabatBerwenang = berwenang.Jabatan
		data.NamaPejabatBerwenang = berwenang.Nama
		data.PangkatPejabatBerwenang = berwenang.Pangkat
		data.NIPPejabatBerwenang = berwenang.NIP
	}

	// Paraf hierarki: urut dari atasan lebih tinggi ke atasan langsung.
	// Untuk Kepala Dinas tidak diisi agar tidak menduplikasi pejabat eksternal.
	if pegawaiLengkap.EselonTingkat != 1 {
		seen := map[string]bool{}
		addParaf := func(p *pejabatTTD) {
			if p == nil || strings.TrimSpace(p.Jabatan) == "" {
				return
			}
			key := strings.ToUpper(strings.TrimSpace(p.Jabatan)) + "|" + strings.TrimSpace(p.NIP)
			if seen[key] {
				return
			}
			seen[key] = true
			data.ParafHierarki = append(data.ParafHierarki, dokumen.ParafPejabat{
				Jabatan: p.Jabatan,
				Nama:    p.Nama,
				NIP:     p.NIP,
			})
		}
		addParaf(atasan2)
		addParaf(atasan1)
	}

	return nil
}
