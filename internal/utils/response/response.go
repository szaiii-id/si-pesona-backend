package response

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"si-pesona-backend/internal/apperror"
)

// ==========================================
// 1. FORMAT RESPONSE BAKU
// ==========================================
type BaseResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// ==========================================
// 2. JSON — KIRIM RESPONSE SUKSES/STANDAR
// ==========================================
// JSON kirim response dengan format baku.
// Kalau gagal encode, log error (tapi jangan crash).
func JSON(w http.ResponseWriter, statusCode int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(BaseResponse{
		Status:  statusCode,
		Message: message,
		Data:    data,
	}); err != nil {
		// Encode gagal (kemungkinan client disconnect).
		// Log tapi jangan kirim response lagi (header sudah terkirim).
		slog.Error("response.JSON: gagal encode",
			"error", err,
			"status", statusCode,
		)
	}
}

// ==========================================
// 3. ERROR — MAP ERROR KE HTTP STATUS
// ==========================================
// Error terima error dari service/handler dan map ke HTTP status
// yang tepat. Handle:
//   - Context timeout / cancellation (NEW)
//   - Client disconnect (NEW)
//   - Custom app errors (existing)
//   - Unknown errors → 500 + log
func Error(w http.ResponseWriter, err error) {
	if err == nil {
		// Defensif: kalau err nil, jangan panic
		JSON(w, http.StatusInternalServerError, "Terjadi kesalahan", nil)
		return
	}

	// ── Default: 500 Internal Server Error ──
	statusCode := http.StatusInternalServerError
	message := apperror.ErrInternalServer.Error()
	shouldLog := true

	switch {
	// ═══ CONTEXT ERRORS (NEW) ═══
	case errors.Is(err, context.DeadlineExceeded):
		// Request timeout — DB lambat atau pool exhausted.
		statusCode = http.StatusGatewayTimeout // 504
		message = "Request timeout, silakan coba lagi"
		shouldLog = true

	case errors.Is(err, context.Canceled):
		// Client disconnect (browser close, test abort).
		// Ini BUKAN error aplikasi — jangan log sebagai error.
		statusCode = http.StatusRequestTimeout // 408
		message = "Request dibatalkan"
		shouldLog = false

	// ═══ BUSINESS ERRORS (pesan spesifik) ═══
	case errors.As(err, new(*apperror.UnprocessableError)):
		var ue *apperror.UnprocessableError
		if errors.As(err, &ue) {
			statusCode = http.StatusUnprocessableEntity
			message = ue.Message
		}
		shouldLog = false

	case errors.As(err, new(*apperror.BusinessError)):
		var be *apperror.BusinessError
		if errors.As(err, &be) {
			switch {
			case errors.Is(err, apperror.ErrDuplicateData):
				statusCode = http.StatusConflict
			case errors.Is(err, apperror.ErrForbidden):
				statusCode = http.StatusForbidden
			case errors.Is(err, apperror.ErrUnauthorized):
				statusCode = http.StatusUnauthorized
			default:
				statusCode = http.StatusBadRequest
			}
			message = be.Message
		}

	// ═══ APP ERRORS (EXISTING) ═══
	case errors.Is(err, apperror.ErrNotFound):
		statusCode = http.StatusNotFound // 404
		message = err.Error()
		shouldLog = false // 404 biasanya bukan error serius

	case errors.Is(err, apperror.ErrDuplicateData):
		statusCode = http.StatusConflict // 409
		message = err.Error()
		shouldLog = false

	case errors.Is(err, apperror.ErrInvalidInput):
		statusCode = http.StatusBadRequest // 400
		message = err.Error()
		shouldLog = false

	case errors.Is(err, apperror.ErrUnauthorized):
		statusCode = http.StatusUnauthorized // 401
		message = err.Error()
		shouldLog = false

	case errors.Is(err, apperror.ErrForbidden):
		statusCode = http.StatusForbidden // 403
		message = err.Error()
		shouldLog = false

	case errors.Is(err, apperror.ErrPasswordChangeRequired):
		statusCode = http.StatusForbidden
		message = err.Error()
		shouldLog = false

	case errors.Is(err, apperror.ErrTooManyRequests):
		statusCode = http.StatusTooManyRequests
		message = err.Error()
		shouldLog = false

	case errors.Is(err, apperror.ErrServiceUnavailable):
		statusCode = http.StatusServiceUnavailable
		message = err.Error()
		shouldLog = true

	// ═══ UNKNOWN ERRORS → 500 + LOG ═══
	default:
		// Unknown error — log dengan detail untuk debugging.
		// Jangan expose detail ke client (security).
		slog.Error("response.Error: unknown error",
			"error", err,
			"type", "unknown",
		)
		shouldLog = false // sudah di-log di atas
	}

	// Log untuk error yang perlu perhatian (timeout, 500)
	if shouldLog {
		slog.Warn("response.Error: request gagal",
			"error", err,
			"status", statusCode,
		)
	}

	JSON(w, statusCode, message, nil)
}

// ==========================================
// 4. ERROR WITH DETAIL — UNTUK DEBUGGING
// ==========================================
// ErrorWithDetail sama seperti Error, tapi expose error detail.
// ⚠️ Pakai hanya di development atau endpoint yang aman.
func ErrorWithDetail(w http.ResponseWriter, err error) {
	if err == nil {
		JSON(w, http.StatusInternalServerError, "Terjadi kesalahan", nil)
		return
	}

	statusCode := http.StatusInternalServerError
	message := err.Error() // ← expose detail

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		statusCode = http.StatusGatewayTimeout
	case errors.Is(err, context.Canceled):
		statusCode = http.StatusRequestTimeout
	case errors.Is(err, apperror.ErrNotFound):
		statusCode = http.StatusNotFound
	case errors.Is(err, apperror.ErrDuplicateData):
		statusCode = http.StatusConflict
	case errors.Is(err, apperror.ErrInvalidInput):
		statusCode = http.StatusBadRequest
	case errors.Is(err, apperror.ErrUnauthorized):
		statusCode = http.StatusUnauthorized
	case errors.Is(err, apperror.ErrForbidden):
		statusCode = http.StatusForbidden
	}

	JSON(w, statusCode, message, nil)
}
