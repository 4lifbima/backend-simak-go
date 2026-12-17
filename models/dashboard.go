package models

import "time"

type DashboardKPI struct {
	TotalMahasiswa   int    `json:"total_mahasiswa"`
	TotalDosen       int    `json:"total_dosen"`
	TotalStaf        int    `json:"total_staf"`
	TotalUsers       int    `json:"total_users"`
	TotalAktif       int    `json:"total_aktif"`
	MahasiswaAktif   int    `json:"mahasiswa_aktif"`
	DosenAktif       int    `json:"dosen_aktif"`
	StafAktif        int    `json:"staf_aktif"`
	MahasiswaGrowth  string `json:"mahasiswa_growth"`
	DosenGrowth      string `json:"dosen_growth"`
	StafGrowth       string `json:"staf_growth"`
	AktifPercentage  int    `json:"aktif_percentage"`
	RecentAddedCount int    `json:"recent_added_count"`
}

type TrendSeries struct {
	Labels     []string `json:"labels"`
	Values     []int    `json:"values"`
	Cumulative []int    `json:"cumulative"`
	Period     string   `json:"period"`
	Category   string   `json:"category"`
}

type DistributionItem struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Count      int    `json:"count"`
	Percentage int    `json:"percentage"`
	Color      string `json:"color"`
}

type Distribution struct {
	Total int                `json:"total"`
	Items []DistributionItem `json:"items"`
}

type RecentEntry struct {
	ID         int       `json:"id"`
	Kode       string    `json:"kode"`
	Nama       string    `json:"nama"`
	Kategori   string    `json:"kategori"`
	Status     string    `json:"status"`
	Keterangan string    `json:"keterangan"`
	CreatedAt  time.Time `json:"created_at"`
}

type DashboardSummary struct {
	KPI          DashboardKPI  `json:"kpi"`
	Trend        TrendSeries   `json:"trend"`
	Distribution Distribution  `json:"distribution"`
	Recent       []RecentEntry `json:"recent"`
	Months       []MonthOption `json:"months"`
}

type MonthOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

