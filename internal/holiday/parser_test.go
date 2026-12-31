package holiday

import (
	"strings"
	"testing"
	"time"
)

func testLoc() *time.Location { return time.FixedZone("WITA", 8*3600) }

func TestParseICSSingleMultiDayFoldCutiBersama(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\n" +
		"BEGIN:VEVENT\r\n" +
		"DTSTART;VALUE=DATE:20270101\r\n" +
		"DTEND;VALUE=DATE:20270102\r\n" +
		"SUMMARY:Tahun Baru 2027\r\n" +
		"END:VEVENT\r\n" +
		"BEGIN:VEVENT\r\n" +
		"DTSTART;VALUE=DATE:20270401\r\n" +
		"DTEND;VALUE=DATE:20270403\r\n" +
		"SUMMARY:Cuti Bersama Lebaran\\, dan \r\n" +
		" Libur\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	entries, err := ParseICS([]byte(ics), testLoc())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("entries=%d, want 3: %+v", len(entries), entries)
	}
	if entries[0].Tanggal.Format("2006-01-02") != "2027-01-01" || entries[0].Jenis != JenisNasional {
		t.Fatalf("entry 0=%+v", entries[0])
	}
	if entries[1].Tanggal.Format("2006-01-02") != "2027-04-01" || entries[2].Tanggal.Format("2006-01-02") != "2027-04-02" {
		t.Fatalf("multi-day entries=%+v", entries[1:])
	}
	if entries[1].Nama != "Cuti Bersama Lebaran, dan Libur" || entries[1].Jenis != JenisCutiBersama {
		t.Fatalf("summary/jenis=%+v", entries[1])
	}
}

func TestParseICSTimezoneWITA(t *testing.T) {
	ics := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART:20261231T160000Z\nSUMMARY:Libur Awal Tahun\nEND:VEVENT\nEND:VCALENDAR\n"
	entries, err := ParseICS([]byte(ics), testLoc())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Tanggal.Format("2006-01-02") != "2027-01-01" {
		t.Fatalf("WITA conversion salah: %+v", entries)
	}
}

func TestParseICSInvalid(t *testing.T) {
	if _, err := ParseICS([]byte("bukan ics"), testLoc()); err == nil {
		t.Fatal("input bukan ICS harus error")
	}
	broken := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART;VALUE=DATE:20271301\nSUMMARY:X\nEND:VEVENT\nEND:VCALENDAR\n"
	if _, err := ParseICS([]byte(broken), testLoc()); err == nil {
		t.Fatal("tanggal rusak harus error")
	}
}

func TestParseJSONOptionalJenis(t *testing.T) {
	data := []byte(`[
		{"tanggal":"2027-01-01","nama":"Tahun Baru"},
		{"tanggal":"2027-03-20","nama":"Cuti Bersama Nyepi"},
		{"tanggal":"2027-05-01","nama":"Hari Buruh","jenis":"cuti_bersama"}
	]`)
	entries, err := ParseJSON(data, testLoc())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || entries[0].Jenis != JenisNasional || entries[1].Jenis != JenisCutiBersama || entries[2].Jenis != JenisCutiBersama {
		t.Fatalf("jenis deteksi salah: %+v", entries)
	}
	if _, err := ParseJSON([]byte(`{"tanggal":"2027-01-01"}`), testLoc()); err == nil {
		t.Fatal("objek bukan array harus error")
	}
	if _, err := ParseJSON([]byte(`[{"tanggal":"2027-01-01","nama":"X","jenis":"libur"}]`), testLoc()); err == nil {
		t.Fatal("jenis tidak valid harus error")
	}
}

func TestDedupeLastWinsAndSanitizeURL(t *testing.T) {
	loc := testLoc()
	entries := []Entry{
		{Tanggal: time.Date(2027, 1, 1, 0, 0, 0, 0, loc), Nama: "Lama", Jenis: JenisNasional},
		{Tanggal: time.Date(2027, 1, 2, 0, 0, 0, 0, loc), Nama: "Dua", Jenis: JenisNasional},
		{Tanggal: time.Date(2027, 1, 1, 0, 0, 0, 0, loc), Nama: "Baru", Jenis: JenisCutiBersama},
	}
	got, dup := Dedupe(entries)
	if dup != 1 || len(got) != 2 || got[0].Nama != "Baru" || got[0].Jenis != JenisCutiBersama {
		t.Fatalf("dedupe=%+v dup=%d", got, dup)
	}
	san := SanitizeURL("https://user:token@example.com/api/feed?token=rahasia#frag")
	if strings.Contains(san, "token") || strings.Contains(san, "rahasia") || !strings.Contains(san, "https://example.com/api/feed") {
		t.Fatalf("sanitize URL salah: %q", san)
	}
}
