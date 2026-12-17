package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"sim-akademik/middleware"
	"sim-akademik/models"
	"sim-akademik/utils"
)

type AuthHandler struct {
	DB              *sql.DB
	JWTSecret       string
	JWTExpiresHours int
	Blacklist       *utils.TokenBlacklist
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data tidak valid.")
		return
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if len(req.Nama) < 2 || len(req.Nama) > 100 {
		utils.WriteError(w, http.StatusBadRequest, "Nama lengkap harus antara 2 hingga 100 karakter.")
		return
	}
	if !utils.IsValidEmail(req.Email) {
		utils.WriteError(w, http.StatusBadRequest, "Format alamat email tidak valid.")
		return
	}
	if len(req.Password) < 6 {
		utils.WriteError(w, http.StatusBadRequest, "Password minimal terdiri dari 6 karakter.")
		return
	}
	if req.Password != req.ConfirmPassword {
		utils.WriteError(w, http.StatusBadRequest, "Konfirmasi password tidak cocok.")
		return
	}

	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		log.Printf("hash password error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memproses password.")
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		"INSERT INTO users (nama, email, password, role) VALUES (?, ?, ?, 'admin')",
		req.Nama, req.Email, hashed,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "Email sudah terdaftar. Silakan gunakan email lain atau login.")
			return
		}
		log.Printf("register insert error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mendaftarkan akun.")
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("register lastInsertId error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil data akun baru.")
		return
	}

	var user models.User
	err = h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nama, email, role, created_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Nama, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		log.Printf("register fetch user error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memuat data akun baru.")
		return
	}

	token, exp, err := utils.GenerateToken(h.JWTSecret, user.ID, user.Email, user.Role, h.JWTExpiresHours)
	if err != nil {
		log.Printf("register generate token error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal membuat token autentikasi.")
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "Registrasi berhasil. Selamat datang di SIM-Akademik!", models.AuthResponse{
		Token:     token,
		ExpiresAt: exp,
		User:      user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data login tidak valid.")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		utils.WriteError(w, http.StatusBadRequest, "Email dan password wajib diisi.")
		return
	}

	var user models.User
	err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nama, email, password, role, created_at FROM users WHERE email = ?",
		req.Email,
	).Scan(&user.ID, &user.Nama, &user.Email, &user.Password, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusUnauthorized, "Email atau password salah.")
			return
		}
		log.Printf("login query error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Terjadi kesalahan saat memproses login.")
		return
	}

	if !utils.CheckPassword(user.Password, req.Password) {
		utils.WriteError(w, http.StatusUnauthorized, "Email atau password salah.")
		return
	}

	token, exp, err := utils.GenerateToken(h.JWTSecret, user.ID, user.Email, user.Role, h.JWTExpiresHours)
	if err != nil {
		log.Printf("login generate token error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal membuat token autentikasi.")
		return
	}

	user.Password = ""
	utils.WriteSuccess(w, http.StatusOK, "Login berhasil.", models.AuthResponse{
		Token:     token,
		ExpiresAt: exp,
		User:      user,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	rawToken := middleware.GetRawToken(r)
	claims, ok := middleware.GetClaims(r)
	if rawToken != "" && h.Blacklist != nil {
		exp := time.Now().Add(time.Duration(h.JWTExpiresHours) * time.Hour)
		if ok && claims.ExpiresAt != nil {
			exp = claims.ExpiresAt.Time
		}
		h.Blacklist.Revoke(rawToken, exp)
	}
	utils.WriteSuccess(w, http.StatusOK, "Logout berhasil.", nil)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Sesi tidak valid.")
		return
	}

	var user models.User
	err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nama, email, role, created_at FROM users WHERE id = ?",
		claims.UserID,
	).Scan(&user.ID, &user.Nama, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusUnauthorized, "Akun pengguna tidak ditemukan.")
			return
		}
		log.Printf("me query error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil profil pengguna.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Profil pengguna berhasil dimuat.", user)
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Sesi tidak valid.")
		return
	}

	var req models.UpdateProfileRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data profil tidak valid.")
		return
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if len(req.Nama) < 2 || len(req.Nama) > 100 {
		utils.WriteError(w, http.StatusBadRequest, "Nama lengkap harus antara 2 hingga 100 karakter.")
		return
	}
	if !utils.IsValidEmail(req.Email) {
		utils.WriteError(w, http.StatusBadRequest, "Format alamat email tidak valid.")
		return
	}

	_, err := h.DB.ExecContext(
		r.Context(),
		"UPDATE users SET nama = ?, email = ? WHERE id = ?",
		req.Nama, req.Email, claims.UserID,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "Email sudah digunakan oleh akun lain.")
			return
		}
		log.Printf("update profile error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui profil.")
		return
	}

	var user models.User
	if err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nama, email, role, created_at FROM users WHERE id = ?",
		claims.UserID,
	).Scan(&user.ID, &user.Nama, &user.Email, &user.Role, &user.CreatedAt); err != nil {
		log.Printf("update profile reload error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Profil diperbarui tetapi gagal memuat ulang.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Profil berhasil diperbarui.", user)
}

func (h *AuthHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Sesi tidak valid.")
		return
	}

	var req models.UpdatePasswordRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data password tidak valid.")
		return
	}

	if req.CurrentPassword == "" || len(req.NewPassword) < 6 {
		utils.WriteError(w, http.StatusBadRequest, "Password saat ini wajib diisi dan password baru minimal 6 karakter.")
		return
	}
	if req.NewPassword != req.ConfirmPassword {
		utils.WriteError(w, http.StatusBadRequest, "Konfirmasi password baru tidak cocok.")
		return
	}

	var currentHash string
	err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT password FROM users WHERE id = ?",
		claims.UserID,
	).Scan(&currentHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusNotFound, "Akun pengguna tidak ditemukan.")
			return
		}
		log.Printf("update password query error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memverifikasi password.")
		return
	}

	if !utils.CheckPassword(currentHash, req.CurrentPassword) {
		utils.WriteError(w, http.StatusBadRequest, "Password saat ini tidak sesuai.")
		return
	}

	newHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		log.Printf("update password hash error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengenkripsi password baru.")
		return
	}

	if _, err := h.DB.ExecContext(
		r.Context(),
		"UPDATE users SET password = ? WHERE id = ?",
		newHash, claims.UserID,
	); err != nil {
		log.Printf("update password exec error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui password.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Password berhasil diperbarui.", nil)
}

