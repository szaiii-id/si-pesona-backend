package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
)

const MaxNomorSuratLampiranSize = 10 * 1024 * 1024

func simpanFileNomorSurat(uploadDir string, nomorID int64, ext string, data []byte) (string, error) {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	if len(data) > MaxNomorSuratLampiranSize {
		return "", apperror.NewBadRequest("ukuran lampiran maksimal 10 MB")
	}
	randBuf := make([]byte, 8)
	if _, err := rand.Read(randBuf); err != nil {
		return "", fmt.Errorf("gagal membuat nama file lampiran: %w", err)
	}
	filename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), hex.EncodeToString(randBuf), ext)
	dir := filepath.Join(uploadDir, "nomor_surat", fmt.Sprintf("%d", nomorID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori lampiran: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, filename), data, 0o644); err != nil {
		return "", fmt.Errorf("gagal menyimpan file lampiran: %w", err)
	}
	return filepath.ToSlash(filepath.Join("nomor_surat", fmt.Sprintf("%d", nomorID), filename)), nil
}
