package seeder

import "testing"

func TestNamaPanggilanOtomatis(t *testing.T) {
	cases := map[string]string{
		"Iwan Fitriady, SH, MH":                        "Iwan",
		"Dr. Tanwiriah, S.Kep, Ns, M.M.Kes":            "Tanwiriah",
		"Muhammad Yasin":                               "Yasin",
		"Muhammad Ja'far, A.Md.Kom.":                   "Ja'far",
		"R. A Farah Diva Apriliani":                    "Farah",
		"Gusti Muhammad Yosalvina Yovani, S.Sos, M.Si": "Yosalvina",
		"St Milian Sari, S.AP":                         "Milian",
		"Muchlis Ridhani, S.Kom":                       "Muchlis",
	}
	for nama, want := range cases {
		if got := NamaPanggilanOtomatis(nama); got != want {
			t.Errorf("NamaPanggilanOtomatis(%q) = %q, want %q", nama, got, want)
		}
	}

	for _, p := range DataPegawaiDinasPariwisata {
		if got := NamaPanggilanOtomatis(p.Nama); got == "" {
			t.Errorf("pegawai %s (%s) tidak mendapat nama panggilan", p.Nama, p.NIP)
		}
	}
}
