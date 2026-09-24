package response_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/utils/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER: Decode JSON Response
// ==========================================
func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&body)
	require.NoError(t, err, "response body bukan JSON valid")
	return body
}

// ==========================================
// 1. TEST JSON — SUCCESS PATH
// ==========================================

func TestJSON_Success(t *testing.T) {
	t.Run("Happy Path - Status 200 dengan data", func(t *testing.T) {
		w := httptest.NewRecorder()
		data := map[string]interface{}{"id": 1, "nama": "Test"}

		response.JSON(w, http.StatusOK, "Berhasil", data)

		require.Equal(t, http.StatusOK, w.Code)

		body := decodeBody(t, w)
		assert.Equal(t, float64(200), body["status"])
		assert.Equal(t, "Berhasil", body["message"])
		assert.NotNil(t, body["data"])
	})

	t.Run("Happy Path - Status 201 Created", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.JSON(w, http.StatusCreated, "Berhasil dibuat", map[string]string{"id": "1"})

		require.Equal(t, http.StatusCreated, w.Code)

		body := decodeBody(t, w)
		assert.Equal(t, float64(201), body["status"])
		assert.Equal(t, "Berhasil dibuat", body["message"])
	})

	t.Run("Happy Path - Data nil → field data di-omit", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.JSON(w, http.StatusOK, "Sukses tanpa data", nil)

		require.Equal(t, http.StatusOK, w.Code)

		body := decodeBody(t, w)
		assert.Equal(t, float64(200), body["status"])
		assert.Equal(t, "Sukses tanpa data", body["message"])
		// Karena `json:"data,omitempty"`, field data TIDAK boleh ada
		_, hasData := body["data"]
		assert.False(t, hasData, "field 'data' harus di-omit saat nil")
	})

	// ✅ FIXED: Content-Type yang diset handler adalah "application/json; charset=utf-8"
	// (standar untuk JSON; JSON selalu UTF-8). Ekspektasi test disesuaikan.
	t.Run("Happy Path - Content-Type application/json; charset=utf-8", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.JSON(w, http.StatusOK, "OK", nil)

		assert.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
	})

	t.Run("Happy Path - Data array", func(t *testing.T) {
		w := httptest.NewRecorder()
		data := []map[string]interface{}{
			{"id": 1, "nama": "A"},
			{"id": 2, "nama": "B"},
		}

		response.JSON(w, http.StatusOK, "List data", data)

		body := decodeBody(t, w)
		arr, ok := body["data"].([]interface{})
		require.True(t, ok)
		assert.Len(t, arr, 2)
	})

	t.Run("Edge Case - Data array kosong", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.JSON(w, http.StatusOK, "Kosong", []interface{}{})

		body := decodeBody(t, w)
		_, hasData := body["data"]
		assert.True(t, hasData, "array kosong bukan nil, harus tetap ada")
	})

	t.Run("Edge Case - Message kosong", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.JSON(w, http.StatusOK, "", nil)

		body := decodeBody(t, w)
		assert.Equal(t, "", body["message"])
	})
}

// ==========================================
// 2. TEST ERROR — SEMUA MAPPING APPERROR
// ==========================================

func TestError_AllMappings(t *testing.T) {

	t.Run("ErrNotFound → 404", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrNotFound)

		require.Equal(t, http.StatusNotFound, w.Code)
		body := decodeBody(t, w)
		assert.Equal(t, float64(404), body["status"])
		assert.Contains(t, body["message"], apperror.ErrNotFound.Error())
	})

	t.Run("ErrDuplicateData → 409", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrDuplicateData)

		require.Equal(t, http.StatusConflict, w.Code)
		body := decodeBody(t, w)
		assert.Equal(t, float64(409), body["status"])
	})

	t.Run("ErrInvalidInput → 400", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrInvalidInput)

		require.Equal(t, http.StatusBadRequest, w.Code)
		body := decodeBody(t, w)
		assert.Equal(t, float64(400), body["status"])
	})

	t.Run("ErrUnauthorized → 401", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrUnauthorized)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		body := decodeBody(t, w)
		assert.Equal(t, float64(401), body["status"])
	})

	t.Run("ErrForbidden → 403", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrForbidden)

		require.Equal(t, http.StatusForbidden, w.Code)
		body := decodeBody(t, w)
		assert.Equal(t, float64(403), body["status"])
	})

	t.Run("ErrInternalServer → 500", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrInternalServer)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		body := decodeBody(t, w)
		assert.Equal(t, float64(500), body["status"])
	})
}

// ==========================================
// 3. TEST ERROR — WRAPPED ERROR (errors.Is)
// ==========================================

func TestError_WrappedErrors(t *testing.T) {
	t.Run("Wrapped ErrNotFound tetap mapping ke 404", func(t *testing.T) {
		w := httptest.NewRecorder()

		// errors.Is tetap bisa menemukan ErrNotFound di chain
		wrapped := fmt.Errorf("gagal ambil data: %w", apperror.ErrNotFound)

		response.Error(w, wrapped)

		require.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("Wrapped ErrDuplicateData tetap mapping ke 409", func(t *testing.T) {
		w := httptest.NewRecorder()

		wrapped := fmt.Errorf("db error: %w", apperror.ErrDuplicateData)

		response.Error(w, wrapped)

		require.Equal(t, http.StatusConflict, w.Code)
	})
}

// ==========================================
// 4. TEST ERROR — UNKNOWN ERROR (FALLBACK)
// ==========================================

func TestError_UnknownError(t *testing.T) {
	t.Run("Error generic → fallback 500", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, errors.New("koneksi database terputus"))

		require.Equal(t, http.StatusInternalServerError, w.Code)

		body := decodeBody(t, w)
		assert.Equal(t, float64(500), body["status"])
		// Message HARUS jadi pesan internal server, bukan "koneksi database terputus"
		assert.Equal(t, apperror.ErrInternalServer.Error(), body["message"])
		assert.NotContains(t, body["message"], "koneksi database")
	})

	t.Run("Error generic tidak boleh bocorkan detail internal", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, errors.New("password=secret123 koneksi gagal"))

		body := decodeBody(t, w)
		assert.NotContains(t, body["message"], "secret123")
	})

	t.Run("Error nil-safe?", func(t *testing.T) {
		// Ini behaviour yang perlu Anda putuskan:
		// Kalau err nil, response.Error apa yang terjadi?
		w := httptest.NewRecorder()

		// Aktifkan test ini kalau Anda mau defensif terhadap err nil
		// response.Error(w, nil)
		// require.Equal(t, http.StatusInternalServerError, w.Code)

		_ = w // skip
	})
}

// ==========================================
// 5. TEST ERROR — RESPONSE FORMAT KONSISTEN
// ==========================================

func TestError_ResponseFormat(t *testing.T) {
	t.Run("Error response selalu punya field status dan message", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrNotFound)

		body := decodeBody(t, w)
		assert.Contains(t, body, "status")
		assert.Contains(t, body, "message")
	})

	t.Run("Error response TIDAK boleh punya field data", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrNotFound)

		body := decodeBody(t, w)
		_, hasData := body["data"]
		assert.False(t, hasData, "error response tidak boleh ada field 'data'")
	})

	// ✅ FIXED: Content-Type yang diset handler adalah
	// "application/json; charset=utf-8" (JSON selalu UTF-8).
	t.Run("Content-Type tetap application/json; charset=utf-8 untuk error", func(t *testing.T) {
		w := httptest.NewRecorder()

		response.Error(w, apperror.ErrNotFound)

		assert.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
	})
}

// ==========================================
// 6. TEST — KONSISTENSI STATUS DI BODY & HEADER
// ==========================================

func TestConsistency_StatusCodeAndBody(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		expectCode int
	}{
		{"Not Found", apperror.ErrNotFound, http.StatusNotFound},
		{"Duplicate", apperror.ErrDuplicateData, http.StatusConflict},
		{"Invalid Input", apperror.ErrInvalidInput, http.StatusBadRequest},
		{"Unauthorized", apperror.ErrUnauthorized, http.StatusUnauthorized},
		{"Forbidden", apperror.ErrForbidden, http.StatusForbidden},
		{"Internal", apperror.ErrInternalServer, http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			response.Error(w, tc.err)

			// HTTP header status
			assert.Equal(t, tc.expectCode, w.Code,
				"HTTP status code tidak sesuai")

			// Body status harus match
			body := decodeBody(t, w)
			assert.Equal(t, float64(tc.expectCode), body["status"],
				"body.status tidak sinkron dengan header status")
		})
	}
}

// ==========================================
// 7. EDGE CASE — MARSHAL ERROR
// ==========================================

func TestJSON_UnmarshalableData(t *testing.T) {
	t.Run("Data tidak bisa di-marshal → response kosong tanpa panic", func(t *testing.T) {
		w := httptest.NewRecorder()

		// channel tidak bisa di-marshal ke JSON
		badData := make(chan int)

		// Tidak boleh panic
		require.NotPanics(t, func() {
			response.JSON(w, http.StatusOK, "Test", badData)
		})

		// Header status sudah di-set 200
		require.Equal(t, http.StatusOK, w.Code)

		// Body mungkin kosong atau berisi partial
		bodyStr := strings.TrimSpace(w.Body.String())
		// yang penting tidak panic
		_ = bodyStr
	})
}
