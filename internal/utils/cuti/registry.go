package cuti

import (
	"fmt"
	"strings"
	"time"
)

const (
	SchemaVersion = 1
	MaxLampiranMB = 5
)

type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Field struct {
	Key         string        `json:"key"`
	Label       string        `json:"label"`
	Type        string        `json:"type"` // text, textarea, date, select
	Required    bool          `json:"required"`
	Options     []FieldOption `json:"options,omitempty"`
	Placeholder string        `json:"placeholder,omitempty"`
	Help        string        `json:"help,omitempty"`
}

type AttachmentRule struct {
	Kategori  string   `json:"kategori"`
	Label     string   `json:"label"`
	Required  bool     `json:"required"`
	Accept    []string `json:"accept"`
	MaxSizeMB int      `json:"max_size_mb"`
}

type Rule struct {
	Kode            string           `json:"kode"`
	Nama            string           `json:"nama"`
	SchemaVersion   int              `json:"schema_version"`
	SatuanDurasi    SatuanDurasi     `json:"satuan_durasi"`
	Fields          []Field          `json:"fields"`
	Attachments     []AttachmentRule `json:"attachments"`
	FallbackGeneric bool             `json:"-"`
}

var standardAttachments = []string{"pdf", "jpg", "jpeg", "png"}

var rules = map[string]*Rule{
	"TAHUNAN": {
		Kode:          "TAHUNAN",
		Nama:          "Cuti Tahunan",
		SchemaVersion: SchemaVersion,
		SatuanDurasi:  SatuanHariKerja,
	},
	"BESAR": {
		Kode:          "BESAR",
		Nama:          "Cuti Besar",
		SchemaVersion: SchemaVersion,
		SatuanDurasi:  SatuanBulan,
		Attachments: []AttachmentRule{
			{Kategori: "bukti_pendukung", Label: "Bukti Pendukung (opsional)", Required: false, Accept: standardAttachments, MaxSizeMB: MaxLampiranMB},
		},
	},
	"SAKIT": {
		Kode:          "SAKIT",
		Nama:          "Cuti Sakit",
		SchemaVersion: SchemaVersion,
		SatuanDurasi:  SatuanHariKalender,
		Fields: []Field{
			{Key: "nomor_surat_dokter", Label: "Nomor Surat Keterangan Dokter", Type: "text", Required: true, Placeholder: "cth: 445/123/RSUD/2026"},
			{Key: "tanggal_surat_dokter", Label: "Tanggal Surat Keterangan Dokter", Type: "date", Required: true},
			{Key: "nama_dokter", Label: "Nama Dokter", Type: "text", Required: false},
			{Key: "faskes", Label: "Fasilitas Kesehatan", Type: "text", Required: false},
		},
		Attachments: []AttachmentRule{
			{Kategori: "surat_keterangan", Label: "Surat Keterangan Dokter", Required: true, Accept: standardAttachments, MaxSizeMB: MaxLampiranMB},
		},
	},
	"MELAHIRKAN": {
		Kode:          "MELAHIRKAN",
		Nama:          "Cuti Melahirkan",
		SchemaVersion: SchemaVersion,
		SatuanDurasi:  SatuanBulan,
		Fields: []Field{
			{Key: "nomor_surat_bidan", Label: "Nomor Surat Keterangan Dokter/Bidan", Type: "text", Required: true, Placeholder: "cth: 445/210/KIA/2026"},
			{Key: "tanggal_surat_bidan", Label: "Tanggal Surat Keterangan Dokter/Bidan", Type: "date", Required: true},
			{Key: "nama_pemberi_keterangan", Label: "Nama Dokter/Bidan", Type: "text", Required: false},
			{Key: "anak_ke", Label: "Persalinan Anak Ke-", Type: "select", Required: false, Options: []FieldOption{
				{Value: "1", Label: "1 (pertama)"},
				{Value: "2", Label: "2 (kedua)"},
				{Value: "3", Label: "3 (ketiga)"},
				{Value: "lebih", Label: "Lebih dari 3"},
			}},
		},
		Attachments: []AttachmentRule{
			{Kategori: "surat_keterangan", Label: "Surat Keterangan Dokter/Bidan", Required: true, Accept: standardAttachments, MaxSizeMB: MaxLampiranMB},
		},
	},
	"ALASAN_PENTING": {
		Kode:          "ALASAN_PENTING",
		Nama:          "Cuti Karena Alasan Penting",
		SchemaVersion: SchemaVersion,
		SatuanDurasi:  SatuanHariKerja,
		Fields: []Field{
			{Key: "kategori_alasan", Label: "Kategori Alasan", Type: "select", Required: true, Options: []FieldOption{
				{Value: "menikah", Label: "Menikah"},
				{Value: "keluarga_sakit", Label: "Keluarga sakit keras"},
				{Value: "keluarga_meninggal", Label: "Keluarga meninggal dunia"},
				{Value: "lainnya", Label: "Lainnya"},
			}},
		},
		Attachments: []AttachmentRule{
			{Kategori: "bukti_pendukung", Label: "Bukti Pendukung (opsional)", Required: false, Accept: standardAttachments, MaxSizeMB: MaxLampiranMB},
		},
	},
	"LUAR_TANGGUNGAN": {
		Kode:          "LUAR_TANGGUNGAN",
		Nama:          "Cuti Di Luar Tanggungan Negara",
		SchemaVersion: SchemaVersion,
		SatuanDurasi:  SatuanTahun,
		Fields: []Field{
			{Key: "nomor_sk_ppk", Label: "Nomor SK PPK/Gubernur (opsional)", Type: "text", Required: false},
			{Key: "tanggal_sk_ppk", Label: "Tanggal SK PPK/Gubernur (opsional)", Type: "date", Required: false},
			{Key: "nomor_pertek_bkn", Label: "Nomor Pertek BKN (opsional)", Type: "text", Required: false},
			{Key: "tanggal_pertek_bkn", Label: "Tanggal Pertek BKN (opsional)", Type: "date", Required: false},
		},
		Attachments: []AttachmentRule{
			{Kategori: "sk_ppk", Label: "SK PPK/Gubernur (opsional)", Required: false, Accept: standardAttachments, MaxSizeMB: MaxLampiranMB},
			{Kategori: "pertek_bkn", Label: "Pertek BKN (opsional)", Required: false, Accept: standardAttachments, MaxSizeMB: MaxLampiranMB},
		},
	},
}

// AllRules mengembalikan seluruh rule standar (untuk schema/test).
func AllRules() []*Rule {
	order := []string{"TAHUNAN", "BESAR", "SAKIT", "MELAHIRKAN", "ALASAN_PENTING", "LUAR_TANGGUNGAN"}
	out := make([]*Rule, 0, len(order))
	for _, k := range order {
		out = append(out, rules[k])
	}
	return out
}

// CariRule mengembalikan rule standar berdasarkan kode, atau fallback generik.
func CariRule(kode string) *Rule {
	key := strings.ToUpper(strings.TrimSpace(kode))
	if r, ok := rules[key]; ok {
		return r
	}
	return &Rule{
		Kode:            key,
		Nama:            key,
		SchemaVersion:   SchemaVersion,
		SatuanDurasi:    SatuanHariKerja,
		FallbackGeneric: true,
	}
}

func (r *Rule) FieldByKey(key string) *Field {
	for i := range r.Fields {
		if r.Fields[i].Key == key {
			return &r.Fields[i]
		}
	}
	return nil
}

func (r *Rule) AttachmentByKategori(kategori string) *AttachmentRule {
	for i := range r.Attachments {
		if r.Attachments[i].Kategori == kategori {
			return &r.Attachments[i]
		}
	}
	return nil
}

func (r *Rule) RequiredAttachmentKategories() []string {
	out := make([]string, 0)
	for _, a := range r.Attachments {
		if a.Required {
			out = append(out, a.Kategori)
		}
	}
	return out
}

// ValidateData memvalidasi dan menormalkan data_tambahan sesuai rule.
func (r *Rule) ValidateData(data map[string]string) (map[string]string, error) {
	normalized := make(map[string]string, len(r.Fields))
	for key, val := range data {
		if r.FieldByKey(key) == nil {
			return nil, fmt.Errorf("field tambahan '%s' tidak dikenal untuk %s", key, r.Nama)
		}
		trimmed := strings.TrimSpace(val)
		if trimmed != "" {
			normalized[key] = trimmed
		}
	}

	for _, f := range r.Fields {
		val := normalized[f.Key]
		if val == "" {
			if f.Required {
				return nil, fmt.Errorf("%s wajib diisi", strings.ToLower(f.Label))
			}
			continue
		}
		switch f.Type {
		case "date":
			if _, err := time.Parse("2006-01-02", val); err != nil {
				return nil, fmt.Errorf("%s harus berupa tanggal valid (YYYY-MM-DD)", strings.ToLower(f.Label))
			}
		case "select":
			valid := false
			for _, opt := range f.Options {
				if opt.Value == val {
					valid = true
					break
				}
			}
			if !valid {
				return nil, fmt.Errorf("%s tidak valid", strings.ToLower(f.Label))
			}
		}
	}
	return normalized, nil
}

// SchemaResponse adalah payload schema form untuk frontend.
type SchemaResponse struct {
	JenisCutiID   int              `json:"jenis_cuti_id,omitempty"`
	Kode          string           `json:"kode"`
	Nama          string           `json:"nama"`
	SchemaVersion int              `json:"schema_version"`
	SatuanDurasi  SatuanDurasi     `json:"satuan_durasi"`
	Fields        []Field          `json:"fields"`
	Attachments   []AttachmentRule `json:"attachments"`
}

func (r *Rule) ToSchemaResponse(jenisCutiID int) SchemaResponse {
	fields := r.Fields
	if fields == nil {
		fields = []Field{}
	}
	attachments := r.Attachments
	if attachments == nil {
		attachments = []AttachmentRule{}
	}
	return SchemaResponse{
		JenisCutiID:   jenisCutiID,
		Kode:          r.Kode,
		Nama:          r.Nama,
		SchemaVersion: r.SchemaVersion,
		SatuanDurasi:  r.SatuanDurasi,
		Fields:        fields,
		Attachments:   attachments,
	}
}
