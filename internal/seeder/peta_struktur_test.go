package seeder

import "testing"

func TestStrukturPKAandUMPEG(t *testing.T) {
	if got := petaParentSatuanKerja[SatkerSekretariat]; got != SatkerDinas {
		t.Fatalf("parent Sekretariat harus %q, got %q", SatkerDinas, got)
	}
	if got := petaParentSatuanKerja[SatkerPKA]; got != SatkerSekretariat {
		t.Fatalf("parent PKA harus %q, got %q", SatkerSekretariat, got)
	}
	if got := petaParentSatuanKerja[SatkerUMPEG]; got != SatkerSekretariat {
		t.Fatalf("parent UMPEG harus %q, got %q", SatkerSekretariat, got)
	}
	if got := petaAliasSatuanKerja[SatkerPKA]; got != AliasPKA {
		t.Fatalf("alias PKA harus %q, got %q", AliasPKA, got)
	}
	if got := petaAliasSatuanKerja[SatkerUMPEG]; got != AliasUMPEG {
		t.Fatalf("alias UMPEG harus %q, got %q", AliasUMPEG, got)
	}
}

func TestSemuaSatkerPegawaiPunyaAlias(t *testing.T) {
	for _, p := range DataPegawaiDinasPariwisata {
		if _, ok := petaAliasSatuanKerja[p.SatuanKerja]; !ok {
			t.Errorf("satuan kerja %q belum memiliki alias", p.SatuanKerja)
		}
		if p.SatuanKerja == SatkerPKA || p.SatuanKerja == SatkerUMPEG {
			if petaParentSatuanKerja[p.SatuanKerja] != SatkerSekretariat {
				t.Errorf("%q harus berada di bawah %q", p.SatuanKerja, SatkerSekretariat)
			}
		}
	}
}
