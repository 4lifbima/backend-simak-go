package handlers

import (
	"database/sql"
	"errors"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"sim-akademik/models"
	"sim-akademik/utils"
)

type MahasiswaHandler struct {
	DB *sql.DB
}

func validateMahasiswa(req *models.MahasiswaRequest) string {
	req.NIM = strings.TrimSpace(req.NIM)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Jurusan = strings.TrimSpace(req.Jurusan)
	req.Status = strings.TrimSpace(req.Status)
	if req.Status == "" {
		req.Status = "Aktif"
	}

	if req.NIM == "" || len(req.NIM) > 20 {
		return "NIM wajib diisi (maksimal 20 karakter)."
	}
	if req.Nama == "" || len(req.Nama) > 100 {
		return "Nama mahasiswa wajib diisi (maksimal 100 karakter)."
	}
	if !utils.IsValidEmail(req.Email) {
		return "Format email mahasiswa tidak valid."
	}
	if req.Jurusan == "" || len(req.Jurusan) > 100 {
		return "Jurusan wajib diisi (maksimal 100 karakter)."
	}
	maxYear := time.Now().Year() + 1
	if req.Angkatan < 1990 || req.Angkatan > maxYear {
		return "Tahun angkatan tidak valid."
	}
	if !utils.IsAllowed(req.Status, "Aktif", "Cuti", "Lulus") {
		return "Status mahasiswa harus Aktif, Cuti, atau Lulus."
	}
	return ""
}

func (h *MahasiswaHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := utils.ParsePagination(r)
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("search"))
	status := strings.TrimSpace(q.Get("status"))
	sortKey := strings.TrimSpace(q.Get("sort"))

	where := []string{"1=1"}
	args := []interface{}{}

	if search != "" {
		like := "%" + search + "%"
		where = append(where, "(nim LIKE ? OR nama LIKE ? OR email LIKE ? OR jurusan LIKE ?)")
		args = append(args, like, like, like, like)
	}
	if status != "" && utils.IsAllowed(status, "Aktif", "Cuti", "Lulus") {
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
	case "nim_asc":
		orderBy = "nim ASC"
	case "angkatan_desc":
		orderBy = "angkatan DESC, nama ASC"
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	countQuery := "SELECT COUNT(*) FROM mahasiswa WHERE " + whereSQL
	if err := h.DB.QueryRowContext(r.Context(), countQuery, args...).Scan(&total); err != nil {
		log.Printf("mahasiswa count error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menghitung data mahasiswa.")
		return
	}

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	listQuery := "SELECT id, nim, nama, email, jurusan, angkatan, status, created_at, updated_at FROM mahasiswa WHERE " + whereSQL + " ORDER BY " + orderBy + " LIMIT ? OFFSET ?"
	rows, err := h.DB.QueryContext(r.Context(), listQuery, listArgs...)
	if err != nil {
		log.Printf("mahasiswa list error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil data mahasiswa.")
		return
	}
	defer rows.Close()

	items := make([]models.Mahasiswa, 0)
	for rows.Next() {
		var m models.Mahasiswa
		if err := rows.Scan(&m.ID, &m.NIM, &m.Nama, &m.Email, &m.Jurusan, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			log.Printf("mahasiswa scan error: %v", err)
			utils.WriteError(w, http.StatusInternalServerError, "Gagal membaca data mahasiswa.")
			return
		}
		items = append(items, m)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	utils.WriteSuccess(w, http.StatusOK, "Data mahasiswa berhasil dimuat.", map[string]interface{}{
		"items": items,
		"pagination": models.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

func (h *MahasiswaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var m models.Mahasiswa
	err = h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nim, nama, email, jurusan, angkatan, status, created_at, updated_at FROM mahasiswa WHERE id = ?",
		id,
	).Scan(&m.ID, &m.NIM, &m.Nama, &m.Email, &m.Jurusan, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusNotFound, "Data mahasiswa tidak ditemukan.")
			return
		}
		log.Printf("mahasiswa get error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal mengambil detail mahasiswa.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Detail mahasiswa berhasil dimuat.", m)
}

func (h *MahasiswaHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.MahasiswaRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data mahasiswa tidak valid.")
		return
	}
	if msg := validateMahasiswa(&req); msg != "" {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		"INSERT INTO mahasiswa (nim, nama, email, jurusan, angkatan, status) VALUES (?, ?, ?, ?, ?, ?)",
		req.NIM, req.Nama, req.Email, req.Jurusan, req.Angkatan, req.Status,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "NIM sudah terdaftar. Gunakan NIM yang berbeda.")
			return
		}
		log.Printf("mahasiswa create error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menambahkan data mahasiswa.")
		return
	}

	id, _ := res.LastInsertId()
	var created models.Mahasiswa
	if err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nim, nama, email, jurusan, angkatan, status, created_at, updated_at FROM mahasiswa WHERE id = ?",
		id,
	).Scan(&created.ID, &created.NIM, &created.Nama, &created.Email, &created.Jurusan, &created.Angkatan, &created.Status, &created.CreatedAt, &created.UpdatedAt); err != nil {
		log.Printf("mahasiswa reload created error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Data berhasil disimpan tetapi gagal dimuat ulang.")
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "Data mahasiswa berhasil ditambahkan.", created)
}

func (h *MahasiswaHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var exists int
	if err := h.DB.QueryRowContext(r.Context(), "SELECT 1 FROM mahasiswa WHERE id = ?", id).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.WriteError(w, http.StatusNotFound, "Data mahasiswa tidak ditemukan.")
			return
		}
		log.Printf("mahasiswa check exists error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memeriksa data mahasiswa.")
		return
	}

	var req models.MahasiswaRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Format data mahasiswa tidak valid.")
		return
	}
	if msg := validateMahasiswa(&req); msg != "" {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	_, err = h.DB.ExecContext(
		r.Context(),
		"UPDATE mahasiswa SET nim = ?, nama = ?, email = ?, jurusan = ?, angkatan = ?, status = ? WHERE id = ?",
		req.NIM, req.Nama, req.Email, req.Jurusan, req.Angkatan, req.Status, id,
	)
	if err != nil {
		if utils.IsDuplicateError(err) {
			utils.WriteError(w, http.StatusConflict, "NIM sudah digunakan oleh mahasiswa lain.")
			return
		}
		log.Printf("mahasiswa update error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal memperbarui data mahasiswa.")
		return
	}

	var updated models.Mahasiswa
	if err := h.DB.QueryRowContext(
		r.Context(),
		"SELECT id, nim, nama, email, jurusan, angkatan, status, created_at, updated_at FROM mahasiswa WHERE id = ?",
		id,
	).Scan(&updated.ID, &updated.NIM, &updated.Nama, &updated.Email, &updated.Jurusan, &updated.Angkatan, &updated.Status, &updated.CreatedAt, &updated.UpdatedAt); err != nil {
		log.Printf("mahasiswa reload updated error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Data berhasil diperbarui tetapi gagal dimuat ulang.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Data mahasiswa berhasil diperbarui.", updated)
}

func (h *MahasiswaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseIDParam(r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.DB.ExecContext(r.Context(), "DELETE FROM mahasiswa WHERE id = ?", id)
	if err != nil {
		log.Printf("mahasiswa delete error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal menghapus data mahasiswa.")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		utils.WriteError(w, http.StatusNotFound, "Data mahasiswa tidak ditemukan.")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Data mahasiswa berhasil dihapus.", nil)
}

