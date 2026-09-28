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
func CorsMiddleware() func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://sipesona:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
}

// ==========================================
// 1b. ALLOW CONTENT TYPE (strip parameter)
// ==========================================
func AllowContentTypeStripped(types ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(types))
	for _, t := range types {
		allowed[strings.ToLower(strings.TrimSpace(t))] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ct := r.Header.Get("Content-Type")

			if ct == "" {
				if r.ContentLength == 0 || r.ContentLength == -1 {
					next.ServeHTTP(w, r)
					return
				}
				http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
				return
			}

			if idx := strings.Index(ct, ";"); idx != -1 {
				ct = ct[:idx]
			}
			ct = strings.ToLower(strings.TrimSpace(ct))

			if !allowed[ct] {
				http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// ==========================================
// 2. AUTH MIDDLEWARE (JWT via Cookie)
// ==========================================
type contextKey string

const (
	ContextKeyUserID contextKey = "user_id"
	ContextKeyNIP    contextKey = "nip"
	ContextKeyRole   contextKey = "role"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("jwt")
		if err != nil || cookie.Value == "" {
			response.Error(w, apperror.ErrUnauthorized)
			return
		}

		claims, err := token.ValidateToken(cookie.Value)
		if err != nil {
			response.Error(w, apperror.ErrUnauthorized)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
		ctx = context.WithValue(ctx, ContextKeyNIP, claims.NIP)
		ctx = context.WithValue(ctx, ContextKeyRole, claims.Role)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ==========================================
// 3. HELPER: AMBIL DATA USER DARI CONTEXT
// ==========================================
func GetUserID(ctx context.Context) int {
	if v, ok := ctx.Value(ContextKeyUserID).(int); ok {
		return v
	}
	return 0
}

func GetNIP(ctx context.Context) string {
	if v, ok := ctx.Value(ContextKeyNIP).(string); ok {
		return v
	}
	return ""
}

func GetRole(ctx context.Context) string {
	if v, ok := ctx.Value(ContextKeyRole).(string); ok {
		return v
	}
	return ""
}

// ==========================================
// 4. REQUIRE ROLE — protect route by role
// ==========================================
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := GetRole(r.Context())
			if role == "" {
				response.Error(w, apperror.ErrUnauthorized)
				return
			}

			for _, allowed := range roles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}

			response.Error(w, apperror.ErrForbidden)
		})
	}
}
