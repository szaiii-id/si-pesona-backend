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

const MaxBuktiPerjalananSize = 10 * 1024 * 1024

func validateBuktiRiilFile(namaAsli string, data []byte) (informasiFileMeta, error) {
	nama, err := validateNamaFileLampiran(namaAsli)
	if err != nil {
		return informasiFileMeta{}, err
	}
	if len(data) == 0 {
		return informasiFileMeta{}, apperror.NewBadRequest("file bukti kosong")
	}
	if len(data) > MaxBuktiPerjalananSize {
		return informasiFileMeta{}, apperror.NewBadRequest("ukuran file bukti maksimal 10 MB")
	}
	ext := strings.ToLower(filepath.Ext(nama))
	switch ext {
	case ".pdf":
		if !strings.HasPrefix(string(data), "%PDF-") || http.DetectContentType(data) != "application/pdf" {
			return informasiFileMeta{}, apperror.NewBadRequest("file PDF tidak valid")
		}
		return informasiFileMeta{Nama: nama, MimeType: "application/pdf", Ext: ".pdf"}, nil
	case ".jpg", ".jpeg":
		if len(data) < 3 || data[0] != 0xFF || data[1] != 0xD8 || data[2] != 0xFF {
			return informasiFileMeta{}, apperror.NewBadRequest("file JPG tidak valid")
		}
		return informasiFileMeta{Nama: nama, MimeType: "image/jpeg", Ext: ".jpg"}, nil
	case ".png":
		if len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
			return informasiFileMeta{}, apperror.NewBadRequest("file PNG tidak valid")
		}
		return informasiFileMeta{Nama: nama, MimeType: "image/png", Ext: ".png"}, nil
	default:
		return informasiFileMeta{}, apperror.NewBadRequest("format bukti harus PDF, JPG, atau PNG")
	}
}

func validateFotoLaporanFile(namaAsli string, data []byte) (informasiFileMeta, error) {
	nama, err := validateNamaFileLampiran(namaAsli)
	if err != nil {
		return informasiFileMeta{}, err
	}
	if len(data) == 0 {
		return informasiFileMeta{}, apperror.NewBadRequest("file foto kosong")
	}
	if len(data) > MaxBuktiPerjalananSize {
		return informasiFileMeta{}, apperror.NewBadRequest("ukuran foto maksimal 10 MB")
	}
	ext := strings.ToLower(filepath.Ext(nama))
	switch ext {
	case ".jpg", ".jpeg":
		if len(data) < 3 || data[0] != 0xFF || data[1] != 0xD8 || data[2] != 0xFF {
			return informasiFileMeta{}, apperror.NewBadRequest("file JPG tidak valid")
		}
		return informasiFileMeta{Nama: nama, MimeType: "image/jpeg", Ext: ".jpg"}, nil
	case ".png":
		if len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
			return informasiFileMeta{}, apperror.NewBadRequest("file PNG tidak valid")
		}
		return informasiFileMeta{Nama: nama, MimeType: "image/png", Ext: ".png"}, nil
	default:
		return informasiFileMeta{}, apperror.NewBadRequest("format foto harus JPG atau PNG")
	}
}

func simpanFilePerjalananSubdir(uploadDir, subdir string, parentID int64, ext string, data []byte) (string, error) {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	if len(data) > MaxBuktiPerjalananSize {
		return "", apperror.NewBadRequest("ukuran file maksimal 10 MB")
	}
	randBuf := make([]byte, 8)
	if _, err := rand.Read(randBuf); err != nil {
		return "", fmt.Errorf("gagal membuat nama file: %w", err)
	}
	filename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), hex.EncodeToString(randBuf), ext)
	relDir := filepath.Join(subdir, fmt.Sprintf("%d", parentID))
	absDir := filepath.Join(uploadDir, relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori file: %w", err)
	}
	if err := os.WriteFile(filepath.Join(absDir, filename), data, 0o644); err != nil {
		return "", fmt.Errorf("gagal menyimpan file: %w", err)
	}
	return filepath.ToSlash(filepath.Join(relDir, filename)), nil
}

func simpanFileBuktiPerjalanan(uploadDir string, buktiID int64, ext string, data []byte) (string, error) {
	return simpanFilePerjalananSubdir(uploadDir, "perjalanan", buktiID, ext, data)
}

func simpanFileLaporanFoto(uploadDir string, laporanID int64, ext string, data []byte) (string, error) {
	return simpanFilePerjalananSubdir(uploadDir, "laporan_pd", laporanID, ext, data)
}

func hapusFileBuktiPerjalanan(uploadDir, relPath string) {
	if strings.TrimSpace(relPath) == "" {
		return
	}
	full, err := resolvePathLampiran(uploadDir, relPath)
	if err != nil {
		return
	}
	_ = os.Remove(full)
}
