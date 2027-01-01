package nomorurut

import "testing"

func TestFormat(t *testing.T) {
	cases := map[int]string{1: "0001", 36: "0036", 999: "0999", 1000: "1000", 10000: "10000"}
	for in, want := range cases {
		if got := Format(in); got != want {
			t.Fatalf("Format(%d)=%q want %q", in, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	for _, raw := range []string{"1", "0001", " 0001 "} {
		v, err := Parse(raw)
		if err != nil || v != 1 {
			t.Fatalf("Parse(%q)=(%d,%v) want 1", raw, v, err)
		}
	}
}
