package holiday

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	JenisNasional    = "nasional"
	JenisCutiBersama = "cuti_bersama"
	MaxImportBytes   = 5 << 20 // 5 MB
)

type Entry struct {
	Tanggal time.Time
	Nama    string
	Jenis   string
}

type jsonEntry struct {
	Tanggal string `json:"tanggal"`
	Nama    string `json:"nama"`
	Jenis   string `json:"jenis"`
}

func NormalizeJenis(raw, nama string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "_")
	switch v {
	case "":
		if strings.Contains(strings.ToLower(nama), "cuti bersama") {
			return JenisCutiBersama, nil
		}
		return JenisNasional, nil
	case JenisNasional, JenisCutiBersama:
		return v, nil
	default:
		return "", fmt.Errorf("jenis %q tidak valid (gunakan nasional atau cuti_bersama)", raw)
	}
}

func ParseFeed(data []byte, loc *time.Location) ([]Entry, error) {
	if loc == nil {
		loc = time.Local
	}
	trimmed := strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff"))
	if trimmed == "" {
		return nil, errors.New("feed kosong")
	}
	if strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{") {
		return ParseJSON([]byte(trimmed), loc)
	}
	if strings.Contains(trimmed, "BEGIN:VCALENDAR") {
		return ParseICS([]byte(trimmed), loc)
	}
	return nil, errors.New("format feed tidak dikenali (harus JSON array atau iCalendar .ics)")
}

func ParseJSON(data []byte, loc *time.Location) ([]Entry, error) {
	if loc == nil {
		loc = time.Local
	}
	var raw []jsonEntry
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("format JSON tidak valid: harus berupa array objek {tanggal, nama, jenis?}")
	}
	if raw == nil {
		return nil, errors.New("format JSON harus berupa array objek")
	}
	entries := make([]Entry, 0, len(raw))
	for i, item := range raw {
		tanggal := strings.TrimSpace(item.Tanggal)
		if tanggal == "" {
			return nil, fmt.Errorf("baris %d: tanggal wajib diisi", i+1)
		}
		t, err := time.ParseInLocation("2006-01-02", tanggal, loc)
		if err != nil {
			return nil, fmt.Errorf("baris %d: tanggal %q tidak valid (format YYYY-MM-DD)", i+1, tanggal)
		}
		nama := strings.TrimSpace(item.Nama)
		if nama == "" {
			return nil, fmt.Errorf("baris %d: nama wajib diisi", i+1)
		}
		jenis, err := NormalizeJenis(item.Jenis, nama)
		if err != nil {
			return nil, fmt.Errorf("baris %d: %w", i+1, err)
		}
		entries = append(entries, Entry{
			Tanggal: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc),
			Nama:    nama,
			Jenis:   jenis,
		})
	}
	return entries, nil
}

type icsTemporal struct {
	dateOnly bool
	value    time.Time
}

func parseICSTemporal(raw string, params map[string]string, loc *time.Location) (icsTemporal, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return icsTemporal{}, errors.New("nilai tanggal kosong")
	}
	if strings.EqualFold(params["VALUE"], "DATE") || (len(v) == 8 && !strings.Contains(v, "T")) {
		t, err := time.ParseInLocation("20060102", v, loc)
		if err != nil {
			return icsTemporal{}, fmt.Errorf("tanggal ICS %q tidak valid", raw)
		}
		return icsTemporal{dateOnly: true, value: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)}, nil
	}

	zone := loc
	if tzid := strings.TrimSpace(params["TZID"]); tzid != "" {
		if l, err := time.LoadLocation(tzid); err == nil {
			zone = l
		}
	}
	if strings.HasSuffix(strings.ToUpper(v), "Z") {
		v = v[:len(v)-1]
		zone = time.UTC
	}
	v = strings.ReplaceAll(v, "-", "")
	v = strings.ReplaceAll(v, ":", "")
	var t time.Time
	var err error
	for _, layout := range []string{"20060102T150405", "20060102T1504", "20060102"} {
		t, err = time.ParseInLocation(layout, v, zone)
		if err == nil {
			break
		}
	}
	if err != nil {
		return icsTemporal{}, fmt.Errorf("tanggal/waktu ICS %q tidak valid", raw)
	}
	t = t.In(loc)
	return icsTemporal{dateOnly: false, value: t}, nil
}

func unfoldICS(data string) []string {
	normalized := strings.ReplaceAll(data, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(out) > 0 {
			out[len(out)-1] += line[1:]
			continue
		}
		out = append(out, line)
	}
	return out
}

func unescapeICS(v string) string {
	replacer := strings.NewReplacer(
		`\n`, " ",
		`\N`, " ",
		`\,`, ",",
		`\;`, ";",
		`\\`, `\`,
	)
	return strings.TrimSpace(replacer.Replace(v))
}

func splitICSProperty(line string) (name string, params map[string]string, value string, ok bool) {
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return "", nil, "", false
	}
	head := line[:idx]
	value = line[idx+1:]
	parts := strings.Split(head, ";")
	name = strings.ToUpper(strings.TrimSpace(parts[0]))
	params = make(map[string]string)
	for _, p := range parts[1:] {
		kv := strings.SplitN(p, "=", 2)
		if len(kv) == 2 {
			params[strings.ToUpper(strings.TrimSpace(kv[0]))] = strings.TrimSpace(kv[1])
		}
	}
	return name, params, value, true
}

func ParseICS(data []byte, loc *time.Location) ([]Entry, error) {
	if loc == nil {
		loc = time.Local
	}
	content := string(data)
	if !strings.Contains(strings.ToUpper(content), "BEGIN:VCALENDAR") {
		return nil, errors.New("format ICS tidak valid: BEGIN:VCALENDAR tidak ditemukan")
	}
	lines := unfoldICS(content)
	entries := make([]Entry, 0)
	inEvent := false
	var dtstart, dtend icsTemporal
	var hasStart, hasEnd bool
	var summary string

	processEvent := func() error {
		if !hasStart {
			return errors.New("VEVENT tidak memiliki DTSTART")
		}
		tanggal := time.Date(dtstart.value.Year(), dtstart.value.Month(), dtstart.value.Day(), 0, 0, 0, 0, loc)
		if strings.TrimSpace(summary) == "" {
			summary = "Hari Libur"
		}
		nama := unescapeICS(summary)
		jenis, err := NormalizeJenis("", nama)
		if err != nil {
			return err
		}
		if hasEnd {
			endDate := time.Date(dtend.value.Year(), dtend.value.Month(), dtend.value.Day(), 0, 0, 0, 0, loc)
			if endDate.After(tanggal) {
				for d := tanggal; d.Before(endDate); d = d.AddDate(0, 0, 1) {
					entries = append(entries, Entry{Tanggal: d, Nama: nama, Jenis: jenis})
				}
				return nil
			}
		}
		entries = append(entries, Entry{Tanggal: tanggal, Nama: nama, Jenis: jenis})
		return nil
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, params, value, ok := splitICSProperty(line)
		if !ok {
			continue
		}
		switch name {
		case "BEGIN":
			if strings.EqualFold(strings.TrimSpace(value), "VEVENT") {
				inEvent = true
				hasStart, hasEnd = false, false
				summary = ""
				dtstart, dtend = icsTemporal{}, icsTemporal{}
			}
		case "END":
			if strings.EqualFold(strings.TrimSpace(value), "VEVENT") && inEvent {
				if err := processEvent(); err != nil {
					return nil, err
				}
				inEvent = false
			}
		case "DTSTART":
			if inEvent {
				t, err := parseICSTemporal(value, params, loc)
				if err != nil {
					return nil, err
				}
				dtstart = t
				hasStart = true
			}
		case "DTEND":
			if inEvent {
				t, err := parseICSTemporal(value, params, loc)
				if err != nil {
					return nil, err
				}
				dtend = t
				hasEnd = true
			}
		case "SUMMARY":
			if inEvent {
				summary = value
			}
		}
	}
	if inEvent {
		return nil, errors.New("format ICS tidak valid: VEVENT tidak ditutup")
	}
	return entries, nil
}

// Dedupe menangani tanggal ganda secara deterministik: baris terakhir menang.
func Dedupe(entries []Entry) ([]Entry, int) {
	byDate := make(map[string]Entry, len(entries))
	duplicates := 0
	for _, e := range entries {
		key := e.Tanggal.Format("2006-01-02")
		if _, exists := byDate[key]; exists {
			duplicates++
		}
		byDate[key] = e
	}
	keys := make([]string, 0, len(byDate))
	for k := range byDate {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]Entry, 0, len(keys))
	for _, k := range keys {
		out = append(out, byDate[k])
	}
	return out, duplicates
}

func SanitizeURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	return u.String()
}

func ValidateFeedURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("HOLIDAY_SYNC_URL tidak valid")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("HOLIDAY_SYNC_URL harus http atau https")
	}
	return nil
}

func ReplaceYear(urlTemplate string, year int) string {
	return strings.ReplaceAll(urlTemplate, "{year}", strconv.Itoa(year))
}

func HasYearPlaceholder(urlTemplate string) bool {
	return strings.Contains(urlTemplate, "{year}")
}
