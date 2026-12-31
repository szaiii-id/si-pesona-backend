package service

import (
	"archive/zip"
	"bytes"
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

const (
	MaxInformasiLampiranSize  = 10 * 1024 * 1024 // 10 MB per file
	MaxInformasiLampiranFiles = 10
	MaxInformasiTotalLampiran = 20
)

type informasiFileMeta struct {
	Nama     string
	MimeType string
	Ext      string
}

func validateNamaFileLampiran(namaAsli string) (string, error) {
	nama := strings.TrimSpace(namaAsli)
	nama = strings.ReplaceAll(nama, "\\", "/")
	nama = filepath.Base(nama)
	nama = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, nama)
	if nama == "" || nama == "." || nama == string(filepath.Separator) {
		return "", apperror.NewBadRequest("nama file tidak valid")
	}
	if len([]rune(nama)) > 255 {
		nama = string([]rune(nama)[:255])
	}
	return nama, nil
}

func validateOfficeZip(data []byte, requiredEntry string) bool {
	if len(data) < 4 || string(data[:4]) != "PK\x03\x04" {
		return false
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, file := range reader.File {
		if file.Name == requiredEntry {
			return true
		}
	}
	return false
}

func validateLampiranInformasi(namaAsli string, data []byte) (informasiFileMeta, error) {
	nama, err := validateNamaFileLampiran(namaAsli)
	if err != nil {
		return informasiFileMeta{}, err
	}
	if len(data) == 0 {
		return informasiFileMeta{}, apperror.NewBadRequest("file lampiran kosong")
	}
	if len(data) > MaxInformasiLampiranSize {
		return informasiFileMeta{}, apperror.NewBadRequest("ukuran lampiran maksimal 10 MB")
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
	case ".docx":
		if !validateOfficeZip(data, "word/document.xml") {
			return informasiFileMeta{}, apperror.NewBadRequest("file DOCX tidak valid")
		}
		return informasiFileMeta{
			Nama:     nama,
			MimeType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			Ext:      ".docx",
		}, nil
	case ".xlsx":
		if !validateOfficeZip(data, "xl/workbook.xml") {
			return informasiFileMeta{}, apperror.NewBadRequest("file XLSX tidak valid")
		}
		return informasiFileMeta{
			Nama:     nama,
			MimeType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			Ext:      ".xlsx",
		}, nil
	case ".pptx":
		if !validateOfficeZip(data, "ppt/presentation.xml") {
			return informasiFileMeta{}, apperror.NewBadRequest("file PPTX tidak valid")
		}
		return informasiFileMeta{
			Nama:     nama,
			MimeType: "application/vnd.openxmlformats-officedocument.presentationml.presentation",
			Ext:      ".pptx",
		}, nil
	default:
		return informasiFileMeta{}, apperror.NewBadRequest("format lampiran harus PDF, DOCX, XLSX, PPTX, JPG, atau PNG")
	}
}

func simpanFileInformasi(uploadDir string, informasiID int64, ext string, data []byte) (string, error) {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	randBuf := make([]byte, 8)
	if _, err := rand.Read(randBuf); err != nil {
		return "", fmt.Errorf("gagal membuat nama file lampiran: %w", err)
	}
	filename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), hex.EncodeToString(randBuf), ext)
	dir := filepath.Join(uploadDir, "informasi", fmt.Sprintf("%d", informasiID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori lampiran: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, filename), data, 0o644); err != nil {
		return "", fmt.Errorf("gagal menyimpan file lampiran: %w", err)
	}
	return filepath.ToSlash(filepath.Join("informasi", fmt.Sprintf("%d", informasiID), filename)), nil
}
