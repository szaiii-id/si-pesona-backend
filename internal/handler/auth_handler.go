package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	service  service.AuthService
	validate *validator.Validate
	appEnv   string
}

func NewAuthHandler(service service.AuthService, validate *validator.Validate, appEnv string) *AuthHandler {
	return &AuthHandler{
		service:  service,
		validate: validate,
		appEnv:   appEnv,
	}
}

func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", h.Login)
		r.Post("/logout", h.Logout)
		r.Get("/me", h.Me)
		r.Post("/change-password", h.ChangePassword)
		r.Get("/users", h.GetAll)
	})
}

func parsePagination(r *http.Request) (page, limit int) {
	page = 1
	limit = 10

	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}

	if v := r.URL.Query().Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	return page, limit
}

// setAuthCookie menulis JWT sebagai httpOnly cookie.
func (h *AuthHandler) setAuthCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     "jwt",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.appEnv == "production",
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	})
}

// Login menangani POST /auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	res, err := h.service.Login(r.Context(), &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	h.setAuthCookie(w, res.Token, 86400)

	response.JSON(w, http.StatusOK, "Login berhasil", map[string]any{
		"user": res.User,
	})
}

// Logout menangani POST /auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.setAuthCookie(w, "", -1)

	response.JSON(w, http.StatusOK, "Logout berhasil", nil)
}

// Me menangani GET /auth/me
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	if userID == 0 {
		response.Error(w, apperror.ErrUnauthorized)
		return
	}

	res, err := h.service.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data user", res)
}

// ChangePassword menangani POST /auth/change-password
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req dto.ChangePasswordRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	userID := GetUserID(r.Context())
	if userID == 0 {
		response.Error(w, apperror.ErrUnauthorized)
		return
	}

	if err := h.service.ChangePassword(r.Context(), userID, &req); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Password berhasil diubah", nil)
}

// GetAll menangani GET /auth/users?search=&page=&limit=
func (h *AuthHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	page, limit := parsePagination(r)

	res, err := h.service.GetAll(r.Context(), search, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data users", res)
}
