package service

import (
	"context"
	"fmt"
	"testing"

	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
)

type fakePegawaiRepoResolver struct {
	repository.PegawaiRepository
	hierarchy map[int64][3]int64
	lengkap   map[int]*entity.PegawaiLengkap
	pejabat   map[string]*entity.Pegawai
	calls     []pejabatCall
}

type pejabatCall struct {
	satkerID  int64
	tingkat   int
	excludeID int
}

func (f *fakePegawaiRepoResolver) FindSatkerHierarchy(_ context.Context, satkerID int64) (int64, int64, int64, error) {
	h := f.hierarchy[satkerID]
	return h[0], h[1], h[2], nil
}

func (f *fakePegawaiRepoResolver) FindPejabatByEselon(_ context.Context, satkerID int64, tingkat, excludeID int) (*entity.Pegawai, error) {
	f.calls = append(f.calls, pejabatCall{satkerID: satkerID, tingkat: tingkat, excludeID: excludeID})
	key := pejabatKey(satkerID, tingkat)
	if p, ok := f.pejabat[key]; ok {
		return p, nil
	}
	return nil, nil
}

func (f *fakePegawaiRepoResolver) FindPegawaiLengkap(_ context.Context, id int) (*entity.PegawaiLengkap, error) {
	if l, ok := f.lengkap[id]; ok {
		return l, nil
	}
	return &entity.PegawaiLengkap{ID: id}, nil
}

func pejabatKey(satkerID int64, tingkat int) string {
	return fmt.Sprintf("%d-%d", satkerID, tingkat)
}

type fakeInstansiProviderResolver struct {
	data *entity.PengaturanInstansi
}

func (f *fakeInstansiProviderResolver) GetEntity(_ context.Context) (*entity.PengaturanInstansi, error) {
	return f.data, nil
}

func (f *fakeInstansiProviderResolver) ReadLogo(_ context.Context) ([]byte, error) {
	return nil, nil
}

func fixturePejabat(id int, nama, nip, jabatan, pangkat string) (*entity.Pegawai, *entity.PegawaiLengkap) {
	return &entity.Pegawai{ID: id, Nama: nama, NIP: nip},
		&entity.PegawaiLengkap{ID: id, Nama: nama, NIP: nip, JabatanNama: jabatan, GolonganPangkat: pangkat}
}

func newResolverFixture(t *testing.T) (*cutiCetakService, *fakePegawaiRepoResolver, func(int) *dokumen.Data) {
	t.Helper()
	repo := &fakePegawaiRepoResolver{
		hierarchy: map[int64][3]int64{
			1: {1, 0, 1},
			2: {2, 1, 1}, // Sekretariat -> Dinas
			3: {3, 2, 1}, // PKA -> Sekretariat -> Dinas
			4: {4, 1, 1}, // Bidang -> Dinas
			5: {5, 4, 1}, // Seksi -> Bidang -> Dinas
		},
		lengkap: map[int]*entity.PegawaiLengkap{},
		pejabat: map[string]*entity.Pegawai{},
	}

	setPejabat := func(satkerID int64, tingkat, id int, nama, nip, jabatan, pangkat string) {
		p, l := fixturePejabat(id, nama, nip, jabatan, pangkat)
		repo.pejabat[pejabatKey(satkerID, tingkat)] = p
		repo.lengkap[id] = l
	}
	setPejabat(3, 3, 103, "Miftahul Chair, SE", "197203121993031005", "Kepala Sub Bagian Perencanaan, Keuangan, dan Aset", "Penata Tingkat I")
	setPejabat(2, 2, 102, "Dr. Tanwiriah", "197608131999032004", "Sekretaris Dinas Pariwisata", "Pembina Tingkat I")
	setPejabat(5, 3, 105, "St Milian Sari", "197003251994032004", "Kepala Seksi Promosi Wisata", "Penata Tingkat I")
	setPejabat(4, 2, 104, "Ahmadin, SE", "197508222010011005", "Kepala Bidang Pemasaran Pariwisata", "Pembina")
	setPejabat(1, 1, 101, "Iwan Fitriady, SH, MH", "196812251998031004", "Kepala Dinas Pariwisata", "Pembina Utama Muda")

	instansi := &fakeInstansiProviderResolver{data: &entity.PengaturanInstansi{
		ID:                 1,
		PejabatAtasJabatan: "Gubernur Kalimantan Selatan",
		PejabatAtasNama:    "Gubernur Kalsel",
		PejabatAtasNIP:     "196000000000000001",
	}}
	svc := &cutiCetakService{pegawaiRepo: repo, instansi: instansi}

	makeData := func(pegawaiID int) *dokumen.Data {
		nip := fmt.Sprintf("NIP-APPLICANT-%d", pegawaiID)
		return &dokumen.Data{
			Pegawai:        &entity.Pegawai{ID: pegawaiID, NIP: nip},
			PegawaiLengkap: &entity.PegawaiLengkap{ID: pegawaiID, NIP: nip},
		}
	}
	return svc, repo, makeData
}

func TestResolvePenandatanganMatriks(t *testing.T) {
	ctx := context.Background()

	t.Run("Non-Eselon staf PKA", func(t *testing.T) {
		svc, repo, makeData := newResolverFixture(t)
		data := makeData(10)
		data.PegawaiLengkap.SatuanKerjaID = 3
		data.PegawaiLengkap.EselonTingkat = 4
		if err := svc.resolvePenandatangan(ctx, data, data.PegawaiLengkap); err != nil {
			t.Fatal(err)
		}
		assertSigner(t, "Atasan1 PKA", data.NamaAtasan1, "MIFTAHUL CHAIR, SE")
		assertSigner(t, "Atasan2 Sekretaris", data.NamaAtasan2, "DR. TANWIRIAH")
		assertSigner(t, "PejabatBerwenang Kadis", data.NamaPejabatBerwenang, "IWAN FITRIADY, SH, MH")
		if len(data.ParafHierarki) != 2 || data.ParafHierarki[0].Nama != "DR. TANWIRIAH" || data.ParafHierarki[1].Nama != "MIFTAHUL CHAIR, SE" {
			t.Fatalf("paraf PKA tidak sesuai: %+v", data.ParafHierarki)
		}
		for _, c := range repo.calls {
			if c.excludeID != 10 {
				t.Fatalf("excludeID harus applicant 10, got %+v", c)
			}
		}
	})

	t.Run("Non-Eselon staf Seksi", func(t *testing.T) {
		svc, _, makeData := newResolverFixture(t)
		data := makeData(11)
		data.PegawaiLengkap.SatuanKerjaID = 5
		data.PegawaiLengkap.EselonTingkat = 4
		if err := svc.resolvePenandatangan(ctx, data, data.PegawaiLengkap); err != nil {
			t.Fatal(err)
		}
		assertSigner(t, "Atasan1 Kasi", data.JabatanAtasan1, "KEPALA SEKSI PROMOSI WISATA")
		assertSigner(t, "Atasan2 Kabid", data.JabatanAtasan2, "KEPALA BIDANG PEMASARAN PARIWISATA")
		assertSigner(t, "PejabatBerwenang Kadis", data.JabatanPejabatBerwenang, "KEPALA DINAS PARIWISATA")
		if len(data.ParafHierarki) != 2 || data.ParafHierarki[0].Jabatan != "KEPALA BIDANG PEMASARAN PARIWISATA" || data.ParafHierarki[1].Jabatan != "KEPALA SEKSI PROMOSI WISATA" {
			t.Fatalf("paraf Seksi tidak sesuai: %+v", data.ParafHierarki)
		}
	})

	t.Run("Pengawas Kasubbag", func(t *testing.T) {
		svc, _, makeData := newResolverFixture(t)
		data := makeData(12)
		data.PegawaiLengkap.SatuanKerjaID = 3
		data.PegawaiLengkap.EselonTingkat = 3
		if err := svc.resolvePenandatangan(ctx, data, data.PegawaiLengkap); err != nil {
			t.Fatal(err)
		}
		assertSigner(t, "Atasan1 Sekretaris", data.NamaAtasan1, "DR. TANWIRIAH")
		if data.NamaAtasan2 != "" {
			t.Fatalf("Atasan2 harus kosong, got %q", data.NamaAtasan2)
		}
		assertSigner(t, "PejabatBerwenang Kadis", data.NamaPejabatBerwenang, "IWAN FITRIADY, SH, MH")
	})

	t.Run("Pengawas Kasi", func(t *testing.T) {
		svc, _, makeData := newResolverFixture(t)
		data := makeData(13)
		data.PegawaiLengkap.SatuanKerjaID = 5
		data.PegawaiLengkap.EselonTingkat = 3
		if err := svc.resolvePenandatangan(ctx, data, data.PegawaiLengkap); err != nil {
			t.Fatal(err)
		}
		assertSigner(t, "Atasan1 Kabid", data.NamaAtasan1, "AHMADIN, SE")
		if data.NamaAtasan2 != "" {
			t.Fatalf("Atasan2 harus kosong, got %q", data.NamaAtasan2)
		}
	})

	t.Run("Administrator Kabid", func(t *testing.T) {
		svc, _, makeData := newResolverFixture(t)
		data := makeData(14)
		data.PegawaiLengkap.SatuanKerjaID = 4
		data.PegawaiLengkap.EselonTingkat = 2
		if err := svc.resolvePenandatangan(ctx, data, data.PegawaiLengkap); err != nil {
			t.Fatal(err)
		}
		assertSigner(t, "Atasan1 Kadis", data.NamaAtasan1, "IWAN FITRIADY, SH, MH")
		if data.NamaAtasan2 != "" {
			t.Fatalf("Atasan2 harus kosong, got %q", data.NamaAtasan2)
		}
		assertSigner(t, "PejabatBerwenang Kadis", data.NamaPejabatBerwenang, "IWAN FITRIADY, SH, MH")
	})

	t.Run("Administrator Sekretaris", func(t *testing.T) {
		svc, _, makeData := newResolverFixture(t)
		data := makeData(15)
		data.PegawaiLengkap.SatuanKerjaID = 2
		data.PegawaiLengkap.EselonTingkat = 2
		if err := svc.resolvePenandatangan(ctx, data, data.PegawaiLengkap); err != nil {
			t.Fatal(err)
		}
		assertSigner(t, "Atasan1 Kadis", data.NamaAtasan1, "IWAN FITRIADY, SH, MH")
		if data.NamaAtasan2 != "" {
			t.Fatalf("Atasan2 harus kosong, got %q", data.NamaAtasan2)
		}
	})

	t.Run("JPT Pratama Kepala Dinas memakai pejabat eksternal", func(t *testing.T) {
		svc, _, makeData := newResolverFixture(t)
		data := makeData(101)
		data.Pegawai.NIP = "196812251998031004"
		data.PegawaiLengkap.SatuanKerjaID = 1
		data.PegawaiLengkap.EselonTingkat = 1
		if err := svc.resolvePenandatangan(ctx, data, data.PegawaiLengkap); err != nil {
			t.Fatal(err)
		}
		if data.NamaPejabatBerwenang != "Gubernur Kalsel" {
			t.Fatalf("pejabat berwenang harus eksternal, got %q", data.NamaPejabatBerwenang)
		}
		if data.NIPPejabatBerwenang == data.Pegawai.NIP || data.NamaPejabatBerwenang == "IWAN FITRIADY, SH, MH" {
			t.Fatalf("Kepala Dinas tidak boleh menandatangani cutinya sendiri: %+v", data)
		}
		if data.NamaAtasan1 != "Gubernur Kalsel" {
			t.Fatalf("atasan1 JPT harus eksternal, got %q", data.NamaAtasan1)
		}
		if len(data.ParafHierarki) != 0 {
			t.Fatalf("paraf JPT harus kosong, got %+v", data.ParafHierarki)
		}
	})
}

func assertSigner(t *testing.T, label, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %q, want %q", label, got, want)
	}
}
