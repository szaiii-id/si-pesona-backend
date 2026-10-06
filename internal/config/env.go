package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// ==========================================
// TIPE CONFIG
// ==========================================
type Config struct {
	DatabaseURL    string
	Port           string
	JWTSecret      string
	JWTExpiryHours string
	AppEnv         string
	TemplateDir    string // ← TAMBAH (untuk cetak DOCX)

	// Instansi (untuk cetak surat)
	Instansi InstansiConfig
}

// ==========================================
// INSTANSI CONFIG
// ==========================================
type InstansiConfig struct {
	Pemprov              string
	Dinas                string
	Alamat               string
	Telepon              string
	Website              string
	Email                string
	Kota                 string
	KodeKlasifikasiSurat string
	KodeInstansiSurat    string
}

// ==========================================
// GLOBAL SINGLETON
// ==========================================
var globalCfg *Config

// ==========================================
// LOAD: BACA ENV + VALIDASI
// ==========================================
func Load() (*Config, error) {
	// 1. Load .env
	for _, path := range []string{".env", "../.env", "../../.env"} {
		if err := godotenv.Load(path); err == nil {
			break
		}
	}

	// 2. Baca env
	cfg := &Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		Port:           os.Getenv("PORT"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTExpiryHours: os.Getenv("JWT_EXPIRY_HOURS"),
		AppEnv:         os.Getenv("APP_ENV"),
		TemplateDir:    os.Getenv("TEMPLATE_DIR"), // ← TAMBAH

		Instansi: InstansiConfig{
			Pemprov:              os.Getenv("INSTANSI_PEMPROV"),
			Dinas:                os.Getenv("INSTANSI_DINAS"),
			Alamat:               os.Getenv("INSTANSI_ALAMAT"),
			Telepon:              os.Getenv("INSTANSI_TELEPON"),
			Website:              os.Getenv("INSTANSI_WEBSITE"),
			Email:                os.Getenv("INSTANSI_EMAIL"),
			Kota:                 os.Getenv("INSTANSI_KOTA"),
			KodeKlasifikasiSurat: os.Getenv("INSTANSI_KODE_KLASIFIKASI"),
			KodeInstansiSurat:    os.Getenv("INSTANSI_KODE_INSTANSI"),
		},
	}

	// 3. Default untuk yang opsional
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.JWTExpiryHours == "" {
		cfg.JWTExpiryHours = "24"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}
	if cfg.TemplateDir == "" {
		cfg.TemplateDir = "templates" // ← default
	}

	// 4. Validasi
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	// 5. Simpan ke global singleton
	globalCfg = cfg

	return cfg, nil
}

// ==========================================
// VALIDATE
// ==========================================
func (c *Config) validate() error {
	var missing []string

	if c.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if c.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}

	if len(missing) > 0 {
		return fmt.Errorf(
			"environment variable wajib belum di-set: %s",
			strings.Join(missing, ", "),
		)
	}

	if len(c.JWTSecret) < 32 {
		return fmt.Errorf(
			"JWT_SECRET terlalu pendek (%d karakter), minimal 32 karakter",
			len(c.JWTSecret),
		)
	}

	return nil
}

// ==========================================
// GET — ambil config global (singleton)
// ==========================================
func Get() *Config {
	if globalCfg == nil {
		panic("config belum di-load. Panggil config.Load() di main.go")
	}
	return globalCfg
}

// ==========================================
// GET INSTANSI — shortcut
// ==========================================
func GetInstansi() InstansiConfig {
	return Get().Instansi
}
