package apperror

import "errors"

var (
	ErrNotFound               = errors.New("data tidak ditemukan di sistem")
	ErrDuplicateData          = errors.New("data sudah terdaftar, silakan gunakan nama lain")
	ErrInvalidInput           = errors.New("format input tidak valid atau tidak lengkap")
	ErrUnauthorized           = errors.New("anda tidak memiliki akses, silakan login kembali")
	ErrForbidden              = errors.New("anda tidak memiliki hak akses untuk melakukan tindakan ini")
	ErrInternalServer         = errors.New("terjadi kesalahan pada server, silakan coba beberapa saat lagi")
	ErrPasswordChangeRequired = errors.New("anda wajib mengganti password terlebih dahulu")
	ErrTooManyRequests        = errors.New("terlalu banyak permintaan, silakan coba lagi nanti")
	ErrServiceUnavailable     = errors.New("layanan pendukung sedang tidak tersedia")
	ErrUnprocessable          = errors.New("dokumen belum lengkap")
)

// BadRequest membuat error bisnis dengan pesan spesifik yang aman ditampilkan.
type BusinessError struct {
	Message string
	Err     error
}

func (e *BusinessError) Error() string { return e.Message }
func (e *BusinessError) Unwrap() error { return e.Err }

func NewBadRequest(message string) error {
	return &BusinessError{Message: message, Err: ErrInvalidInput}
}

func NewConflict(message string) error {
	return &BusinessError{Message: message, Err: ErrDuplicateData}
}

// UnprocessableError membawa detail kelengkapan dokumen untuk respons 422.
type UnprocessableError struct {
	Message string
	Details any
}

func (e *UnprocessableError) Error() string { return e.Message }
func (e *UnprocessableError) Unwrap() error { return ErrUnprocessable }

func NewUnprocessable(message string, details any) error {
	return &UnprocessableError{Message: message, Details: details}
}
