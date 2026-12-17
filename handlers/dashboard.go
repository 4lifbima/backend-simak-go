package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"sim-akademik/models"
	"sim-akademik/utils"
)

type DashboardHandler struct {
	DB *sql.DB
}

var indoMonths = [...]string{
	"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

var indoMonthsShort = [...]string{
	"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

func (h *DashboardHandler) countTable(ctx context.Context, table, where string, args ...interface{}) int {
	query := "SELECT COUNT(*) FROM " + table
	if where != "" {
		query += " WHERE " + where
	}
	var c int
	if err := h.DB.QueryRowContext(ctx, query, args...).Scan(&c); err != nil {
		log.Printf("dashboard count error (%s): %v", table, err)
		return 0
	}
	return c
}

func formatGrowth(recent, total int) string {
	if total == 0 {
		return "0%"
	}
	prev := total - recent
	if prev <= 0 {
		if recent > 0 {
			return fmt.Sprintf("+%d%%", 100)
		}
		return "0%"
	}
	pct := int(math.Round(float64(recent) * 100.0 / float64(prev)))
	if pct < 0 {
		return fmt.Sprintf("%d%%", pct)
	}
	return fmt.Sprintf("+%d%%", pct)
}

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now()
	since30 := now.AddDate(0, 0, -30)
	since7 := now.AddDate(0, 0, -7)

	category := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("category")))
	if !utils.IsAllowed(category, "all", "mahasiswa", "dosen", "staf") {
		category = "all"
	}
	period := strings.TrimSpace(r.URL.Query().Get("month"))
	if period == "" {
		period = "6m"
	}

	totalMhs := h.countTable(ctx, "mahasiswa", "")
	totalDosen := h.countTable(ctx, "dosen", "")
	totalStaf := h.countTable(ctx, "staf_administrasi", "")
	totalUsers := h.countTable(ctx, "users", "")

	mhsAktif := h.countTable(ctx, "mahasiswa", "status = ?", "Aktif")
	dosenAktif := h.countTable(ctx, "dosen", "status = ?", "Aktif")
	stafAktif := h.countTable(ctx, "staf_administrasi", "status = ?", "Aktif")
	totalAktif := mhsAktif + dosenAktif + stafAktif
	totalMaster := totalMhs + totalDosen + totalStaf

	mhsRecent := h.countTable(ctx, "mahasiswa", "created_at >= ?", since30)
	dosenRecent := h.countTable(ctx, "dosen", "created_at >= ?", since30)
	stafRecent := h.countTable(ctx, "staf_administrasi", "created_at >= ?", since30)
	added7 := h.countTable(ctx, "mahasiswa", "created_at >= ?", since7) +
		h.countTable(ctx, "dosen", "created_at >= ?", since7) +
		h.countTable(ctx, "staf_administrasi", "created_at >= ?", since7)

	aktifPct := 0
	if totalMaster > 0 {
		aktifPct = int(math.Round(float64(totalAktif) * 100.0 / float64(totalMaster)))
	}

	kpi := models.DashboardKPI{
		TotalMahasiswa:   totalMhs,
		TotalDosen:       totalDosen,
		TotalStaf:        totalStaf,
		TotalUsers:       totalUsers,
		TotalAktif:       totalAktif,
		MahasiswaAktif:   mhsAktif,
		DosenAktif:       dosenAktif,
		StafAktif:        stafAktif,
		MahasiswaGrowth:  formatGrowth(mhsRecent, totalMhs),
		DosenGrowth:      formatGrowth(dosenRecent, totalDosen),
		StafGrowth:       formatGrowth(stafRecent, totalStaf),
		AktifPercentage:  aktifPct,
		RecentAddedCount: added7,
	}

	// Distribution across 4 exact DESIGN.md accent colors.
	totalAll := totalMhs + totalDosen + totalStaf + totalUsers
	pct := func(v int) int {
		if totalAll == 0 {
			return 0
		}
		return int(math.Round(float64(v) * 100.0 / float64(totalAll)))
	}
	distItems := []models.DistributionItem{
		{Key: "mahasiswa", Label: "Mahasiswa", Count: totalMhs, Percentage: pct(totalMhs), Color: "#F97316"},
		{Key: "dosen", Label: "Dosen", Count: totalDosen, Percentage: pct(totalDosen), Color: "#3B82F6"},
		{Key: "staf", Label: "Staf Admin", Count: totalStaf, Percentage: pct(totalStaf), Color: "#EC4899"},
		{Key: "users", Label: "Pengguna", Count: totalUsers, Percentage: pct(totalUsers), Color: "#6366F1"},
	}

	// Build available month dropdown options.
	months := []models.MonthOption{
		{Value: "6m", Label: "6 Bulan Terakhir"},
		{Value: "30d", Label: "30 Hari Terakhir"},
	}
	firstOfCurrent := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	for i := 0; i < 6; i++ {
		m := firstOfCurrent.AddDate(0, -i, 0)
		months = append(months, models.MonthOption{
			Value: m.Format("2006-01"),
			Label: fmt.Sprintf("%s %d", indoMonths[m.Month()], m.Year()),
		})
	}

	trend := h.buildTrend(ctx, category, period, now)
	recent := h.fetchRecent(ctx, 20)

	utils.WriteSuccess(w, http.StatusOK, "Ringkasan dashboard berhasil dimuat.", models.DashboardSummary{
		KPI:   kpi,
		Trend: trend,
		Distribution: models.Distribution{
			Total: totalAll,
			Items: distItems,
		},
		Recent: recent,
		Months: months,
	})
}

func (h *DashboardHandler) countInCategoryRange(ctx context.Context, category string, start, end time.Time) int {
	tables := []string{"mahasiswa", "dosen", "staf_administrasi"}
	switch category {
	case "mahasiswa":
		tables = []string{"mahasiswa"}
	case "dosen":
		tables = []string{"dosen"}
	case "staf":
		tables = []string{"staf_administrasi"}
	}
	sum := 0
	for _, t := range tables {
		if start.IsZero() {
			sum += h.countTable(ctx, t, "created_at < ?", end)
		} else {
			sum += h.countTable(ctx, t, "created_at >= ? AND created_at < ?", start, end)
		}
	}
	return sum
}

func (h *DashboardHandler) buildTrend(ctx context.Context, category, period string, now time.Time) models.TrendSeries {
	labels := make([]string, 0)
	values := make([]int, 0)
	cumulative := make([]int, 0)
	loc := now.Location()

	if period == "30d" {
		endDay := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)
		startDay := endDay.AddDate(0, 0, -30)
		running := h.countInCategoryRange(ctx, category, time.Time{}, startDay)
		buckets := []int{0, 5, 10, 15, 20, 25, 30}
		for i := 0; i < len(buckets)-1; i++ {
			bStart := startDay.AddDate(0, 0, buckets[i])
			bEnd := startDay.AddDate(0, 0, buckets[i+1])
			added := h.countInCategoryRange(ctx, category, bStart, bEnd)
			running += added
			labelDate := bEnd.AddDate(0, 0, -1)
			labels = append(labels, fmt.Sprintf("%d %s", labelDate.Day(), indoMonthsShort[labelDate.Month()]))
			values = append(values, added)
			cumulative = append(cumulative, running)
		}
	} else if parsed, err := time.ParseInLocation("2006-01", period, loc); err == nil {
		monthStart := parsed
		nextMonth := monthStart.AddDate(0, 1, 0)
		daysInMonth := int(nextMonth.Sub(monthStart).Hours() / 24)
		cuts := []int{1, 5, 10, 15, 20, 25, daysInMonth}
		running := h.countInCategoryRange(ctx, category, time.Time{}, monthStart)
		prevStart := monthStart
		for _, day := range cuts {
			if day > daysInMonth {
				day = daysInMonth
			}
			bEnd := monthStart.AddDate(0, 0, day)
			added := h.countInCategoryRange(ctx, category, prevStart, bEnd)
			running += added
			labels = append(labels, fmt.Sprintf("%d %s", day, indoMonthsShort[monthStart.Month()]))
			values = append(values, added)
			cumulative = append(cumulative, running)
			prevStart = bEnd
		}
	} else {
		// Default: 6 months including current month.
		period = "6m"
		firstOfCurrent := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		windowStart := firstOfCurrent.AddDate(0, -5, 0)
		running := h.countInCategoryRange(ctx, category, time.Time{}, windowStart)
		for i := 5; i >= 0; i-- {
			mStart := firstOfCurrent.AddDate(0, -i, 0)
			mEnd := mStart.AddDate(0, 1, 0)
			added := h.countInCategoryRange(ctx, category, mStart, mEnd)
			running += added
			labels = append(labels, fmt.Sprintf("%s %d", indoMonthsShort[mStart.Month()], mStart.Year()%100))
			values = append(values, added)
			cumulative = append(cumulative, running)
		}
	}

	return models.TrendSeries{
		Labels:     labels,
		Values:     values,
		Cumulative: cumulative,
		Period:     period,
		Category:   category,
	}
}

func (h *DashboardHandler) fetchRecent(ctx context.Context, limit int) []models.RecentEntry {
	query := `
		SELECT id, kode, nama, kategori, status, keterangan, created_at FROM (
			SELECT id, nim AS kode, nama, 'Mahasiswa' AS kategori, CAST(status AS CHAR) AS status, jurusan AS keterangan, created_at FROM mahasiswa
			UNION ALL
			SELECT id, nidn AS kode, nama, 'Dosen' AS kategori, CAST(status AS CHAR) AS status, bidang_keahlian AS keterangan, created_at FROM dosen
			UNION ALL
			SELECT id, nip AS kode, nama, 'Staf' AS kategori, CAST(status AS CHAR) AS status, unit_kerja AS keterangan, created_at FROM staf_administrasi
		) AS combined
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`
	rows, err := h.DB.QueryContext(ctx, query, limit)
	if err != nil {
		log.Printf("dashboard recent query error: %v", err)
		return make([]models.RecentEntry, 0)
	}
	defer rows.Close()

	items := make([]models.RecentEntry, 0)
	for rows.Next() {
		var e models.RecentEntry
		if err := rows.Scan(&e.ID, &e.Kode, &e.Nama, &e.Kategori, &e.Status, &e.Keterangan, &e.CreatedAt); err != nil {
			log.Printf("dashboard recent scan error: %v", err)
			continue
		}
		items = append(items, e)
	}
	return items
}

