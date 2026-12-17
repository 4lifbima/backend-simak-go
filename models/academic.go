package models

import "time"

type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type Mahasiswa struct {
	ID        int       `json:"id"`
	NIM       string    `json:"nim"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	Jurusan   string    `json:"jurusan"`
	Angkatan  int       `json:"angkatan"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MahasiswaRequest struct {
	NIM      string `json:"nim"`
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Jurusan  string `json:"jurusan"`
	Angkatan int    `json:"angkatan"`
	Status   string `json:"status"`
}

type Dosen struct {
	ID                int       `json:"id"`
	NIDN              string    `json:"nidn"`
	Nama              string    `json:"nama"`
	Email             string    `json:"email"`
	BidangKeahlian    string    `json:"bidang_keahlian"`
	JabatanFungsional string    `json:"jabatan_fungsional"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type DosenRequest struct {
	NIDN              string `json:"nidn"`
	Nama              string `json:"nama"`
	Email             string `json:"email"`
	BidangKeahlian    string `json:"bidang_keahlian"`
	JabatanFungsional string `json:"jabatan_fungsional"`
	Status            string `json:"status"`
}

type Staf struct {
	ID        int       `json:"id"`
	NIP       string    `json:"nip"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	UnitKerja string    `json:"unit_kerja"`
	Jabatan   string    `json:"jabatan"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StafRequest struct {
	NIP       string `json:"nip"`
	Nama      string `json:"nama"`
	Email     string `json:"email"`
	UnitKerja string `json:"unit_kerja"`
	Jabatan   string `json:"jabatan"`
	Status    string `json:"status"`
}

