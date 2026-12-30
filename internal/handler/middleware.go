package handler

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func CorsMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Content-Disposition", "Link"},
		AllowCredentials: false,
		MaxAge:           600,
	})
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		level := slog.LevelInfo
		if rec.status >= 500 {
			level = slog.LevelError
		} else if rec.status >= 400 {
			level = slog.LevelWarn
		}
		slog.Log(r.Context(), level, "http request",
			"request_id", middleware.GetReqID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"bytes", rec.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

func MaxBodyBytes(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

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
			if !allowed[strings.ToLower(strings.TrimSpace(ct))] {
				http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type contextKey string

const (
	ContextKeyUserID     contextKey = "user_id"
	ContextKeyPegawaiID  contextKey = "pegawai_id"
	ContextKeyNIP        contextKey = "nip"
	ContextKeyRole       contextKey = "role"
	ContextKeyMustChange contextKey = "must_change_password"
	ContextKeyTokenVer   contextKey = "token_version"
)

func AuthMiddleware(authService service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := strings.TrimSpace(r.Header.Get("Authorization"))
			if header == "" {
				response.Error(w, apperror.ErrUnauthorized)
				return
			}
			parts := strings.Fields(header)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
				response.Error(w, apperror.ErrUnauthorized)
				return
			}
			principal, err := authService.Authenticate(r.Context(), parts[1])
			if err != nil {
				response.Error(w, err)
				return
			}
			ctx := r.Context()
			ctx = context.WithValue(ctx, ContextKeyUserID, principal.ID)
			ctx = context.WithValue(ctx, ContextKeyPegawaiID, principal.PegawaiID)
			ctx = context.WithValue(ctx, ContextKeyNIP, principal.NIP)
			ctx = context.WithValue(ctx, ContextKeyRole, principal.Role)
			ctx = context.WithValue(ctx, ContextKeyMustChange, principal.MustChangePassword)
			ctx = context.WithValue(ctx, ContextKeyTokenVer, principal.TokenVersion)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserID(ctx context.Context) int {
	if v, ok := ctx.Value(ContextKeyUserID).(int); ok {
		return v
	}
	return 0
}

func GetPegawaiID(ctx context.Context) int {
	if v, ok := ctx.Value(ContextKeyPegawaiID).(int); ok {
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

func MustChangePassword(ctx context.Context) bool {
	if v, ok := ctx.Value(ContextKeyMustChange).(bool); ok {
		return v
	}
	return false
}

func RequirePasswordChanged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if MustChangePassword(r.Context()) {
			response.Error(w, apperror.ErrPasswordChangeRequired)
			return
		}
		next.ServeHTTP(w, r)
	})
}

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

// RequireWriteRole mengizinkan semua user terautentikasi membaca data,
// tetapi hanya role tertentu yang boleh melakukan mutasi.
func RequireWriteRole(roles ...string) func(http.Handler) http.Handler {
	guard := RequireRole(roles...)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
			default:
				guard(next).ServeHTTP(w, r)
			}
		})
	}
}

type rateBucket struct {
	count int
	reset time.Time
}

type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]*rateBucket
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, buckets: make(map[string]*rateBucket)}
}

func (l *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		now := time.Now()
		l.mu.Lock()
		b, ok := l.buckets[ip]
		if !ok || now.After(b.reset) {
			b = &rateBucket{count: 0, reset: now.Add(l.window)}
			l.buckets[ip] = b
		}
		b.count++
		allowed := b.count <= l.limit
		remaining := l.limit - b.count
		if remaining < 0 {
			remaining = 0
		}
		l.mu.Unlock()

		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(l.limit))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(l.window.Seconds())))
			response.Error(w, apperror.ErrTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
