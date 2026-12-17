package handlers

import (
	"database/sql"
	"errors"
	"log"
	"math"
	"net/http"
	"strings"

	"sim-akademik/models"
	"sim-akademik/utils"
)

type StafHandler struct {
	DB *sql.DB
}

func validateStaf(req *models.StafRequest) string {
	req.NIP = strings.TrimSpace(req.NIP)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.UnitKerja = strings.TrimSpace(req.UnitKerja)
	req.Jabatan = strings.TrimSpace(req.Jabatan)
	req.Status = strings.TrimSpace(req.Status)
	if req.Status == "" {
		req.Status = "Aktif"
	}

	if req.NIP == "" || len(req.NIP) > 30 {
		return "NIP wajib diisi (maksimal 30 karakter)."
	}
	if req.Nama == "" || len(req.Nama) > 100 {
		return "Nama staf wajib diisi (maksimal 100 karakter)."
	}
	if !utils.IsValidEmail(req.Email) {
		return "Format email staf tidak valid."
	}
	if req.UnitKerja == "" || len(req.UnitKerja) > 100 {
		return "Unit kerja wajib diisi (maksimal 100 karakter)."
	}
	if req.Jabatan == "" || len(req.Jabatan) > 100 {
		return "Jabatan wajib diisi (maksimal 100 karakter)."
	}
	if !utils.IsAllowed(req.Status, "Aktif", "Non-Aktif") {
		return "Status staf harus Aktif atau Non-Aktif."
	}
	return ""
}

func (h *StafHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := utils.ParsePagination(r)
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("search"))
	status := strings.TrimSpace(q.Get("status"))
	sortKey := strings.TrimSpace(q.Get("sort"))

	where := []string{"1=1"}
	args := []interface{}{}

	if search != "" {
		like := "%" + search + "%"
		where = append(where, "(nip LIKE ? OR nama LIKE ? OR email LIKE ? OR unit_kerja LIKE ? OR jabatan LIKE ?)")
		args = append(args, like, like, like, like, like)
	}
	if status != "" && utils.IsAllowed(status, "Aktif", "Non-Aktif") {
		where = append(where, "status = ?")
		args = append(args, status)
	}

	orderBy := "created_at DESC, id DESC"
	switch sortKey {
	case "oldest":
		orderBy = "created_at ASC, id ASC"
	case "nama_asc":
		orderBy = "nama ASC"
	case "nama_desc":
		orderBy = "nama DESC"
	case "nip_asc":
		orderBy = "nip ASC"
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := h.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM staf_administrasi WHERE "+whereSQL, args...).Scan(&total); err != nil {
		log.Printf("staf count error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menghitung data staf.")
		return
	}

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	rows, err := h.DB.QueryContext(
		r.Context(),
		"SELECT id, nip, nama, email, unit_kerja, jabatan, status, created_at, updated_at FROM staf_administrasi WHERE "+whereSQL+" ORDER BY "+orderBy+" LIMIT ? OFFSET ?",
		listArgs...,
	)
	if err != nil {
		log.Printf("staf list error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil data staf.")
		return
	}
	defer rows.Close()

	items := make([]models.Staf, 0)
	for rows.Next() {
		var s models.Staf
		if err := rows.Scan(&s.ID, &s.NIP, &s.Nama, &s.Email, &s.UnitKerja, &s.Jabatan, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			log.Printf("staf scan error: %v", err)
			utils.WriteError(w, http.StatusInternalServerError, "Gagal membaca data staf.")
			return
		}
		items = append(items, s)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	utils.WriteSuccess(w, http.StatusOK, "Data staf administrasi berhasil dimuat.", map[string]interface{}{
		"items": items,
		"pagination": models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

func (h *StafHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var s models.Staf
	err = h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nip, nama, email, unit_kerja, jabatan, status, created_at, updated_at FROM staf_administrasi WHERE id = ?",
		id,
	).Scan(&s.ID, &s.NIP, &s.Nama, &s.Email, &s.UnitKerja, &s.Jabatan, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusNotFound, "Data staf tidak ditemukan.")
			return
		}
		log.Printf("staf get error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil detail staf.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Detail staf administrasi berhasil dimuat.", s)
}

func (h *StafHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.StafRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data staf tidak valid.")
		return
	}
	if msg := validateStaf(&req); msg != "" {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		"INSERT INTO staf_administrasi (nip, nama, email, unit_kerja, jabatan, status) VALUES (?, ?, ?, ?, ?, ?)",
		req.NIP, req.Nama, req.Email, req.UnitKerja, req.Jabatan, req.Status,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "NIP sudah terdaftar. Gunakan NIP yang berbeda.")
			return
		}
		log.Printf("staf create error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menambahkan data staf.")
		return
	}

	id, _ := res.LastInsertId()
	var created models.Staf
	if err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nip, nama, email, unit_kerja, jabatan, status, created_at, updated_at FROM staf_administrasi WHERE id = ?",
		id,
	).Scan(&created.ID, &created.NIP, &created.Nama, &created.Email, &created.UnitKerja, &created.Jabatan, &created.Status, &created.CreatedAt, &created.UpdatedAt); err != nil {
		log.Printf("staf reload created error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Data berhasil disimpan tetapi gagal dimuat ulang.")
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "Data staf administrasi berhasil ditambahkan.", created)
}

func (h *StafHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var exists int
	if err := h.DB.QueryRowContext(r.Context(), "SELECT 1 FROM staf_administrasi WHERE id = ?", id).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusNotFound, "Data staf tidak ditemukan.")
			return
		}
		log.Printf("staf check exists error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memeriksa data staf.")
		return
	}

	var req models.StafRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data staf tidak valid.")
		return
	}
	if msg := validateStaf(&req); msg != "" {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	_, err = h.DB.ExecContext(
		r.Context(),
		"UPDATE staf_administrasi SET nip = ?, nama = ?, email = ?, unit_kerja = ?, jabatan = ?, status = ? WHERE id = ?",
		req.NIP, req.Nama, req.Email, req.UnitKerja, req.Jabatan, req.Status, id,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "NIP sudah digunakan oleh staf lain.")
			return
		}
		log.Printf("staf update error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui data staf.")
		return
	}

	var updated models.Staf
	if err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nip, nama, email, unit_kerja, jabatan, status, created_at, updated_at FROM staf_administrasi WHERE id = ?",
		id,
	).Scan(&updated.ID, &updated.NIP, &updated.Nama, &updated.Email, &updated.UnitKerja, &updated.Jabatan, &updated.Status, &updated.CreatedAt, &updated.UpdatedAt); err != nil {
		log.Printf("staf reload updated error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Data berhasil diperbarui tetapi gagal dimuat ulang.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Data staf administrasi berhasil diperbarui.", updated)
}

func (h *StafHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.DB.ExecContext(r.Context(), "DELETE FROM staf_administrasi WHERE id = ?", id)
	if err != nil {
		log.Printf("staf delete error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menghapus data staf.")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		utils.WriteError(w, http.StatusNotFound, "Data staf tidak ditemukan.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Data staf administrasi berhasil dihapus.", nil)
}

