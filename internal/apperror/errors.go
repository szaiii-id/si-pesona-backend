package apperror

import "errors"

// ==========================================
// SENTRALISASI ERROR BISNIS
// ==========================================

var (
	ErrNotFound       = errors.New("data tidak ditemukan di sistem")
	ErrDuplicateData  = errors.New("data sudah terdaftar, silakan gunakan nama lain")
	ErrInvalidInput   = errors.New("format input tidak valid atau tidak lengkap")
	ErrUnauthorized   = errors.New("anda tidak memiliki akses, silakan login kembali")
	ErrForbidden      = errors.New("anda tidak memiliki hak akses untuk melakukan tindakan ini")
	ErrInternalServer = errors.New("terjadi kesalahan pada server, silakan coba beberapa saat lagi")
)
