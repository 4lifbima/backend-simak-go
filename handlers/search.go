package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strings"

	"sim-akademik/utils"
)

type SearchHandler struct {
	DB *sql.DB
}

type SearchItem struct {
	ID       int    `json:"id"`
	Kode     string `json:"kode"`
	Nama     string `json:"nama"`
	Subtitle string `json:"subtitle"`
	Kategori string `json:"kategori"`
	Status   string `json:"status"`
	Route    string `json:"route"`
}

func (h *SearchHandler) GlobalSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		utils.WriteSuccess(w, http.StatusOK, "Hasil pencarian.", make([]SearchItem, 0))
		return
	}

	like := "%" + q + "%"
	query := `
		SELECT id, kode, nama, subtitle, kategori, status, route FROM (
			SELECT id, nim AS kode, nama, jurusan AS subtitle, 'Mahasiswa' AS kategori, CAST(status AS CHAR) AS status, '/mahasiswa' AS route, created_at
			FROM mahasiswa WHERE nim LIKE ? OR nama LIKE ? OR email LIKE ? OR jurusan LIKE ?
			UNION ALL
			SELECT id, nidn AS kode, nama, bidang_keahlian AS subtitle, 'Dosen' AS kategori, CAST(status AS CHAR) AS status, '/dosen' AS route, created_at
			FROM dosen WHERE nidn LIKE ? OR nama LIKE ? OR email LIKE ? OR bidang_keahlian LIKE ?
			UNION ALL
			SELECT id, nip AS kode, nama, unit_kerja AS subtitle, 'Staf' AS kategori, CAST(status AS CHAR) AS status, '/staf' AS route, created_at
			FROM staf_administrasi WHERE nip LIKE ? OR nama LIKE ? OR email LIKE ? OR unit_kerja LIKE ?
		) AS results
		ORDER BY created_at DESC
		LIMIT 10
	`
	rows, err := h.DB.QueryContext(r.Context(), query,
		like, like, like, like,
		like, like, like, like,
		like, like, like, like,
	)
	if err != nil {
		log.Printf("global search error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "Gagal melakukan pencarian.")
		return
	}
	defer rows.Close()

	items := make([]SearchItem, 0)
	for rows.Next() {
		var item SearchItem
		if err := rows.Scan(&item.ID, &item.Kode, &item.Nama, &item.Subtitle, &item.Kategori, &item.Status, &item.Route); err != nil {
			continue
		}
		items = append(items, item)
	}

	utils.WriteSuccess(w, http.StatusOK, "Hasil pencarian.", items)
}

