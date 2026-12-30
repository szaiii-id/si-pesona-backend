package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
)

const MaxLampiranSize = 5 * 1024 * 1024

var allowedLampiranKategori = map[string]bool{
	"surat_keterangan": true,
	"bukti_pendukung":  true,
	"sk_ppk":           true,
	"pertek_bkn":       true,
	"lainnya":          true,
}

func validateKategoriLampiran(kategori string) (string, error) {
	k := strings.ToLower(strings.TrimSpace(kategori))
	if !allowedLampiranKategori[k] {
		return "", apperror.NewBadRequest("kategori lampiran tidak valid")
	}
	return k, nil
}

// validateLampiranUpload memvalidasi ukuran, ekstensi, dan magic bytes file.
func validateLampiranUpload(kategori, namaAsli string, data []byte) (string, string, string, string, error) {
	kategori, err := validateKategoriLampiran(kategori)
	if err != nil {
		return "", "", "", "", err
	}
	nama := filepath.Base(strings.TrimSpace(namaAsli))
	if nama == "" || nama == "." || nama == string(filepath.Separator) {
		return "", "", "", "", apperror.NewBadRequest("nama file tidak valid")
	}
	if len([]rune(nama)) > 255 {
		nama = string([]rune(nama)[:255])
	}
	if len(data) == 0 {
		return "", "", "", "", apperror.NewBadRequest("file lampiran kosong")
	}
	if len(data) > MaxLampiranSize {
		return "", "", "", "", apperror.NewBadRequest("ukuran lampiran maksimal 5 MB")
	}

	ext := strings.ToLower(filepath.Ext(nama))
	detected := http.DetectContentType(data)
	switch ext {
	case ".pdf":
		if detected != "application/pdf" || !strings.HasPrefix(string(data), "%PDF-") {
			return "", "", "", "", apperror.NewBadRequest("file PDF tidak valid")
		}
		return kategori, nama, "application/pdf", ".pdf", nil
	case ".jpg", ".jpeg":
		if detected != "image/jpeg" || len(data) < 3 || data[0] != 0xFF || data[1] != 0xD8 || data[2] != 0xFF {
			return "", "", "", "", apperror.NewBadRequest("file JPG tidak valid")
		}
		return kategori, nama, "image/jpeg", ".jpg", nil
	case ".png":
		if detected != "image/png" || len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
			return "", "", "", "", apperror.NewBadRequest("file PNG tidak valid")
		}
		return kategori, nama, "image/png", ".png", nil
	default:
		return "", "", "", "", apperror.NewBadRequest("format lampiran harus PDF, JPG, atau PNG")
	}
}

func simpanFileLampiran(uploadDir string, pengajuanID int, ext string, data []byte) (string, error) {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	if len(data) > MaxLampiranSize {
		return "", apperror.NewBadRequest("ukuran lampiran maksimal 5 MB")
	}
	randBuf := make([]byte, 8)
	if _, err := rand.Read(randBuf); err != nil {
		return "", fmt.Errorf("gagal membuat nama file lampiran: %w", err)
	}
	filename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), hex.EncodeToString(randBuf), ext)
	relPath := filepath.ToSlash(filepath.Join("cuti", fmt.Sprintf("%d", pengajuanID), filename))
	absDir := filepath.Join(uploadDir, "cuti", fmt.Sprintf("%d", pengajuanID))
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori lampiran: %w", err)
	}
	if err := os.WriteFile(filepath.Join(absDir, filename), data, 0o644); err != nil {
		return "", fmt.Errorf("gagal menyimpan file lampiran: %w", err)
	}
	return relPath, nil
}

func resolvePathLampiran(uploadDir, relPath string) (string, error) {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	base, err := filepath.Abs(uploadDir)
	if err != nil {
		return "", err
	}
	cleanRel := filepath.Clean(filepath.FromSlash(relPath))
	if filepath.IsAbs(cleanRel) || strings.HasPrefix(cleanRel, "..") {
		return "", apperror.NewBadRequest("path lampiran tidak valid")
	}
	full := filepath.Join(base, cleanRel)
	absFull, err := filepath.Abs(full)
	if err != nil {
		return "", err
	}
	if absFull != base && !strings.HasPrefix(absFull, base+string(filepath.Separator)) {
		return "", apperror.NewBadRequest("path lampiran tidak valid")
	}
	return absFull, nil
}

func hapusFileLampiran(uploadDir, relPath string) {
	full, err := resolvePathLampiran(uploadDir, relPath)
	if err != nil {
		return
	}
	_ = os.Remove(full)
}
