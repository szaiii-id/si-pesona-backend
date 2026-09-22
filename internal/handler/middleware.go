package handler

import (
	"context"
	"net/http"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/utils/response"
	"si-pesona-backend/internal/utils/token"

	"github.com/go-chi/cors"
)

// ==========================================
// 1. CORS MIDDLEWARE
// ==========================================
// CorsMiddleware mengatur izin akses antar domain (FE ke BE)
func CorsMiddleware() func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://sipesona:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Simpan status izin di memori browser selama 5 menit
	})
}

// ==========================================
// 2. AUTH MIDDLEWARE (JWT)
// ==========================================
// Context key untuk menyimpan claims di request context.
// Pakai tipe custom (bukan string biasa) agar tidak bentrok dengan key lain.
type contextKey string

const (
	ContextKeyUserID contextKey = "user_id"
	ContextKeyNIP    contextKey = "nip"
	ContextKeyRole   contextKey = "role"
)

// AuthMiddleware memverifikasi JWT di header Authorization.
//
// Pemakaian:
//   - Header harus berisi: "Authorization: Bearer <token>"
//   - Kalau tidak ada / invalid → 401 Unauthorized
//   - Kalau valid → claims disimpan di context, lanjut ke handler
//
// ⚠️ Status saat ini: BELUM DIAKTIFKAN di router.
// Akan diaktifkan setelah frontend login page selesai.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Ambil header Authorization
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.Error(w, apperror.ErrUnauthorized)
			return
		}

		// 2. Format harus "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Error(w, apperror.ErrUnauthorized)
			return
		}

		tokenString := parts[1]
		if tokenString == "" {
			response.Error(w, apperror.ErrUnauthorized)
			return
		}

		// 3. Validasi token
		claims, err := token.ValidateToken(tokenString)
		if err != nil {
			response.Error(w, apperror.ErrUnauthorized)
			return
		}

		// 4. Simpan claims ke context
		ctx := r.Context()
		ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
		ctx = context.WithValue(ctx, ContextKeyNIP, claims.NIP)
		ctx = context.WithValue(ctx, ContextKeyRole, claims.Role)

		// 5. Lanjut ke handler dengan context baru
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ==========================================
// 3. HELPER: AMBIL DATA USER DARI CONTEXT
// ==========================================
// GetUserID mengambil user_id dari context. Return 0 kalau tidak ada.
func GetUserID(ctx context.Context) int {
	if v, ok := ctx.Value(ContextKeyUserID).(int); ok {
		return v
	}
	return 0
}

// GetNIP mengambil NIP dari context. Return "" kalau tidak ada.
func GetNIP(ctx context.Context) string {
	if v, ok := ctx.Value(ContextKeyNIP).(string); ok {
		return v
	}
	return ""
}

// GetRole mengambil role dari context. Return "" kalau tidak ada.
func GetRole(ctx context.Context) string {
	if v, ok := ctx.Value(ContextKeyRole).(string); ok {
		return v
	}
	return ""
}
