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

type DosenHandler struct {
	DB *sql.DB
}

func validateDosen(req *models.DosenRequest) string {
	req.NIDN = strings.TrimSpace(req.NIDN)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.BidangKeahlian = strings.TrimSpace(req.BidangKeahlian)
	req.JabatanFungsional = strings.TrimSpace(req.JabatanFungsional)
	req.Status = strings.TrimSpace(req.Status)
	if req.JabatanFungsional == "" {
		req.JabatanFungsional = "Asisten Ahli"
	}
	if req.Status == "" {
		req.Status = "Aktif"
	}

	if req.NIDN == "" || len(req.NIDN) > 20 {
		return "NIDN wajib diisi (maksimal 20 karakter)."
	}
	if req.Nama == "" || len(req.Nama) > 100 {
		return "Nama dosen wajib diisi (maksimal 100 karakter)."
	}
	if !utils.IsValidEmail(req.Email) {
		return "Format email dosen tidak valid."
	}
	if req.BidangKeahlian == "" || len(req.BidangKeahlian) > 100 {
		return "Bidang keahlian wajib diisi (maksimal 100 karakter)."
	}
	if len(req.JabatanFungsional) > 100 {
		return "Jabatan fungsional maksimal 100 karakter."
	}
	if !utils.IsAllowed(req.Status, "Aktif", "Cuti", "Pensiun") {
		return "Status dosen harus Aktif, Cuti, atau Pensiun."
	}
	return ""
}

func (h *DosenHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := utils.ParsePagination(r)
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("search"))
	status := strings.TrimSpace(q.Get("status"))
	sortKey := strings.TrimSpace(q.Get("sort"))

	where := []string{"1=1"}
	args := []interface{}{}

	if search != "" {
		like := "%" + search + "%"
		where = append(where, "(nidn LIKE ? OR nama LIKE ? OR email LIKE ? OR bidang_keahlian LIKE ? OR jabatan_fungsional LIKE ?)")
		args = append(args, like, like, like, like, like)
	}
	if status != "" && utils.IsAllowed(status, "Aktif", "Cuti", "Pensiun") {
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
	case "nidn_asc":
		orderBy = "nidn ASC"
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := h.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM dosen WHERE "+whereSQL, args...).Scan(&total); err != nil {
		log.Printf("dosen count error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menghitung data dosen.")
		return
	}

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	rows, err := h.DB.QueryContext(
		r.Context(),
		"SELECT id, nidn, nama, email, bidang_keahlian, jabatan_fungsional, status, created_at, updated_at FROM dosen WHERE "+whereSQL+" ORDER BY "+orderBy+" LIMIT ? OFFSET ?",
		listArgs...,
	)
	if err != nil {
		log.Printf("dosen list error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil data dosen.")
		return
	}
	defer rows.Close()

	items := make([]models.Dosen, 0)
	for rows.Next() {
		var d models.Dosen
		if err := rows.Scan(&d.ID, &d.NIDN, &d.Nama, &d.Email, &d.BidangKeahlian, &d.JabatanFungsional, &d.Status, &d.CreatedAt, &d.UpdatedAt); err != nil {
			log.Printf("dosen scan error: %v", err)
			utils.WriteError(w, http.StatusInternalServerError, "Gagal membaca data dosen.")
			return
		}
		items = append(items, d)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	utils.WriteSuccess(w, http.StatusOK, "Data dosen berhasil dimuat.", map[string]interface{}{
		"items": items,
		"pagination": models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

func (h *DosenHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var d models.Dosen
	err = h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nidn, nama, email, bidang_keahlian, jabatan_fungsional, status, created_at, updated_at FROM dosen WHERE id = ?",
		id,
	).Scan(&d.ID, &d.NIDN, &d.Nama, &d.Email, &d.BidangKeahlian, &d.JabatanFungsional, &d.Status, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusNotFound, "Data dosen tidak ditemukan.")
			return
		}
		log.Printf("dosen get error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil detail dosen.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Detail dosen berhasil dimuat.", d)
}

func (h *DosenHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.DosenRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data dosen tidak valid.")
		return
	}
	if msg := validateDosen(&req); msg != "" {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		"INSERT INTO dosen (nidn, nama, email, bidang_keahlian, jabatan_fungsional, status) VALUES (?, ?, ?, ?, ?, ?)",
		req.NIDN, req.Nama, req.Email, req.BidangKeahlian, req.JabatanFungsional, req.Status,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "NIDN sudah terdaftar. Gunakan NIDN yang berbeda.")
			return
		}
		log.Printf("dosen create error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menambahkan data dosen.")
		return
	}

	id, _ := res.LastInsertId()
	var created models.Dosen
	if err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nidn, nama, email, bidang_keahlian, jabatan_fungsional, status, created_at, updated_at FROM dosen WHERE id = ?",
		id,
	).Scan(&created.ID, &created.NIDN, &created.Nama, &created.Email, &created.BidangKeahlian, &created.JabatanFungsional, &created.Status, &created.CreatedAt, &created.UpdatedAt); err != nil {
		log.Printf("dosen reload created error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Data berhasil disimpan tetapi gagal dimuat ulang.")
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "Data dosen berhasil ditambahkan.", created)
}

func (h *DosenHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var exists int
	if err := h.DB.QueryRowContext(r.Context(), "SELECT 1 FROM dosen WHERE id = ?", id).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusNotFound, "Data dosen tidak ditemukan.")
			return
		}
		log.Printf("dosen check exists error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memeriksa data dosen.")
		return
	}

	var req models.DosenRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data dosen tidak valid.")
		return
	}
	if msg := validateDosen(&req); msg != "" {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	_, err = h.DB.ExecContext(
		r.Context(),
		"UPDATE dosen SET nidn = ?, nama = ?, email = ?, bidang_keahlian = ?, jabatan_fungsional = ?, status = ? WHERE id = ?",
		req.NIDN, req.Nama, req.Email, req.BidangKeahlian, req.JabatanFungsional, req.Status, id,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "NIDN sudah digunakan oleh dosen lain.")
			return
		}
		log.Printf("dosen update error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui data dosen.")
		return
	}

	var updated models.Dosen
	if err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nidn, nama, email, bidang_keahlian, jabatan_fungsional, status, created_at, updated_at FROM dosen WHERE id = ?",
		id,
	).Scan(&updated.ID, &updated.NIDN, &updated.Nama, &updated.Email, &updated.BidangKeahlian, &updated.JabatanFungsional, &updated.Status, &updated.CreatedAt, &updated.UpdatedAt); err != nil {
		log.Printf("dosen reload updated error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Data berhasil diperbarui tetapi gagal dimuat ulang.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Data dosen berhasil diperbarui.", updated)
}

func (h *DosenHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.DB.ExecContext(r.Context(), "DELETE FROM dosen WHERE id = ?", id)
	if err != nil {
		log.Printf("dosen delete error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menghapus data dosen.")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		utils.WriteError(w, http.StatusNotFound, "Data dosen tidak ditemukan.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Data dosen berhasil dihapus.", nil)
}

