package config

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/go-sql-driver/mysql"
	"sim-akademik/utils"
)

func ConnectDB(dsn string) (*sql.DB, error) {
	// Ensure parseTime=true is enabled so TIMESTAMP columns scan into time.Time.
	cfg, err := mysql.ParseDSN(dsn)
	if err == nil {
		if !cfg.ParseTime {
			cfg.ParseTime = true
		}
		if cfg.Loc == time.UTC {
			cfg.Loc = time.Local
		}
		dsn = cfg.FormatDSN()
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal ping database MySQL: %w", err)
	}

	return db, nil
}

func MigrateDB(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			nama VARCHAR(100) NOT NULL,
			email VARCHAR(100) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			role ENUM('admin', 'staf', 'user') DEFAULT 'admin',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		`CREATE TABLE IF NOT EXISTS mahasiswa (
			id INT AUTO_INCREMENT PRIMARY KEY,
			nim VARCHAR(20) NOT NULL UNIQUE,
			nama VARCHAR(100) NOT NULL,
			email VARCHAR(100) NOT NULL,
			jurusan VARCHAR(100) NOT NULL,
			angkatan YEAR NOT NULL,
			status ENUM('Aktif', 'Cuti', 'Lulus') DEFAULT 'Aktif',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		`CREATE TABLE IF NOT EXISTS dosen (
			id INT AUTO_INCREMENT PRIMARY KEY,
			nidn VARCHAR(20) NOT NULL UNIQUE,
			nama VARCHAR(100) NOT NULL,
			email VARCHAR(100) NOT NULL,
			bidang_keahlian VARCHAR(100) NOT NULL,
			jabatan_fungsional VARCHAR(100) DEFAULT 'Asisten Ahli',
			status ENUM('Aktif', 'Cuti', 'Pensiun') DEFAULT 'Aktif',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		`CREATE TABLE IF NOT EXISTS staf_administrasi (
			id INT AUTO_INCREMENT PRIMARY KEY,
			nip VARCHAR(30) NOT NULL UNIQUE,
			nama VARCHAR(100) NOT NULL,
			email VARCHAR(100) NOT NULL,
			unit_kerja VARCHAR(100) NOT NULL,
			jabatan VARCHAR(100) NOT NULL,
			status ENUM('Aktif', 'Non-Aktif') DEFAULT 'Aktif',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("migrasi tabel gagal: %w", err)
		}
	}
	return nil
}

// SeedDB inserts initial realistic academic data only when each table is empty.
func SeedDB(db *sql.DB) error {
	now := time.Now()

	var userCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount); err != nil {
		return err
	}
	if userCount == 0 {
		adminHash, err := utils.HashPassword("admin123")
		if err != nil {
			return err
		}
		seedUsers := []struct {
			nama, email, role string
			daysAgo           int
		}{
			{"Admin Akademik", "admin@simakademik.ac.id", "admin", 90},
			{"Nadia Putri", "nadia.staf@simakademik.ac.id", "staf", 45},
			{"Rizky Pratama", "rizky.user@simakademik.ac.id", "user", 18},
		}
		for _, u := range seedUsers {
			_, err := db.Exec(
				"INSERT IGNORE INTO users (nama, email, password, role, created_at) VALUES (?, ?, ?, ?, ?)",
				u.nama, u.email, adminHash, u.role, now.AddDate(0, 0, -u.daysAgo),
			)
			if err != nil {
				return err
			}
		}
		log.Println("Seed akun default selesai (admin@simakademik.ac.id / admin123)")
	}

	var mhsCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM mahasiswa").Scan(&mhsCount); err != nil {
		return err
	}
	if mhsCount == 0 {
		seedMhs := []struct {
			nim, nama, email, jurusan, status string
			angkatan, daysAgo                 int
		}{
			{"202201001", "Alya Rahmawati", "alya.rahmawati@kampus.ac.id", "Teknik Informatika", "Aktif", 2022, 145},
			{"202201002", "Bagas Saputra", "bagas.saputra@kampus.ac.id", "Sistem Informasi", "Aktif", 2022, 130},
			{"202201003", "Citra Lestari", "citra.lestari@kampus.ac.id", "Ilmu Komputer", "Lulus", 2021, 118},
			{"202301004", "Dimas Anggara", "dimas.anggara@kampus.ac.id", "Teknik Informatika", "Aktif", 2023, 102},
			{"202301005", "Eka Wulandari", "eka.wulandari@kampus.ac.id", "Sains Data", "Cuti", 2023, 88},
			{"202301006", "Fajar Nugroho", "fajar.nugroho@kampus.ac.id", "Rekayasa Perangkat Lunak", "Aktif", 2023, 74},
			{"202401007", "Gita Permata", "gita.permata@kampus.ac.id", "Sistem Informasi", "Aktif", 2024, 60},
			{"202401008", "Hendra Wijaya", "hendra.wijaya@kampus.ac.id", "Teknik Komputer", "Aktif", 2024, 48},
			{"202401009", "Intan Maharani", "intan.maharani@kampus.ac.id", "Sains Data", "Aktif", 2024, 34},
			{"202401010", "Joko Susanto", "joko.susanto@kampus.ac.id", "Teknik Informatika", "Cuti", 2022, 22},
			{"202501011", "Kirana Dewi", "kirana.dewi@kampus.ac.id", "Sistem Informasi", "Aktif", 2025, 14},
			{"202501012", "Lukman Hakim", "lukman.hakim@kampus.ac.id", "Ilmu Komputer", "Aktif", 2025, 8},
			{"202501013", "Maya Kartika", "maya.kartika@kampus.ac.id", "Teknik Informatika", "Aktif", 2025, 4},
			{"202101014", "Naufal Hidayat", "naufal.hidayat@kampus.ac.id", "Rekayasa Perangkat Lunak", "Lulus", 2021, 2},
			{"202501015", "Olivia Salsabila", "olivia.salsabila@kampus.ac.id", "Sains Data", "Aktif", 2025, 1},
		}
		for _, m := range seedMhs {
			ts := now.AddDate(0, 0, -m.daysAgo)
			_, err := db.Exec(
				"INSERT IGNORE INTO mahasiswa (nim, nama, email, jurusan, angkatan, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
				m.nim, m.nama, m.email, m.jurusan, m.angkatan, m.status, ts, ts,
			)
			if err != nil {
				return err
			}
		}
	}

	var dosenCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM dosen").Scan(&dosenCount); err != nil {
		return err
	}
	if dosenCount == 0 {
		seedDosen := []struct {
			nidn, nama, email, bidang, jabatan, status string
			daysAgo                                    int
		}{
			{"0412058001", "Dr. Budi Santoso, M.Kom.", "budi.santoso@kampus.ac.id", "Kecerdasan Buatan", "Lektor Kepala", "Aktif", 140},
			{"0423078202", "Prof. Dr. Sri Wahyuni, M.T.", "sri.wahyuni@kampus.ac.id", "Sistem Terdistribusi", "Guru Besar", "Aktif", 115},
			{"0408118503", "Andi Kurniawan, S.Kom., M.Cs.", "andi.kurniawan@kampus.ac.id", "Rekayasa Perangkat Lunak", "Lektor", "Aktif", 86},
			{"0419048804", "Dr. Ratna Sari, M.Si.", "ratna.sari@kampus.ac.id", "Sains Data & Statistik", "Lektor", "Aktif", 62},
			{"0427099005", "Dedi Prasetyo, M.Kom.", "dedi.prasetyo@kampus.ac.id", "Keamanan Siber", "Asisten Ahli", "Cuti", 38},
			{"0405027006", "Dr. Ir. Bambang Haryono, M.T.", "bambang.haryono@kampus.ac.id", "Jaringan Komputer", "Lektor Kepala", "Pensiun", 20},
			{"0414069107", "Lina Marlina, S.T., M.Eng.", "lina.marlina@kampus.ac.id", "Komputasi Awan", "Asisten Ahli", "Aktif", 9},
			{"0421088708", "Dr. Arif Rahman, M.Kom.", "arif.rahman@kampus.ac.id", "Interaksi Manusia Komputer", "Lektor", "Aktif", 3},
		}
		for _, d := range seedDosen {
			ts := now.AddDate(0, 0, -d.daysAgo)
			_, err := db.Exec(
				"INSERT IGNORE INTO dosen (nidn, nama, email, bidang_keahlian, jabatan_fungsional, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
				d.nidn, d.nama, d.email, d.bidang, d.jabatan, d.status, ts, ts,
			)
			if err != nil {
				return err
			}
		}
	}

	var stafCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM staf_administrasi").Scan(&stafCount); err != nil {
		return err
	}
	if stafCount == 0 {
		seedStaf := []struct {
			nip, nama, email, unit, jabatan, status string
			daysAgo                                 int
		}{
			{"198501122010011001", "Rina Kusuma", "rina.kusuma@kampus.ac.id", "Biro Akademik", "Kepala Bagian Akademik", "Aktif", 132},
			{"198904252014022002", "Agus Setiawan", "agus.setiawan@kampus.ac.id", "Keuangan & SPP", "Staf Administrasi Keuangan", "Aktif", 95},
			{"199207182018031003", "Dewi Anggraini", "dewi.anggraini@kampus.ac.id", "Kemahasiswaan", "Koordinator Beasiswa", "Aktif", 55},
			{"198710032012041004", "Yusuf Maulana", "yusuf.maulana@kampus.ac.id", "UPT Teknologi Informasi", "Administrator Sistem", "Aktif", 27},
			{"199502142020052005", "Siti Nurhaliza", "siti.nurhaliza@kampus.ac.id", "Perpustakaan Pusat", "Pustakawan", "Non-Aktif", 11},
			{"199311292019061006", "Teguh Wibowo", "teguh.wibowo@kampus.ac.id", "Tata Usaha Fakultas", "Staf Operasional", "Aktif", 2},
		}
		for _, s := range seedStaf {
			ts := now.AddDate(0, 0, -s.daysAgo)
			_, err := db.Exec(
				"INSERT IGNORE INTO staf_administrasi (nip, nama, email, unit_kerja, jabatan, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
				s.nip, s.nama, s.email, s.unit, s.jabatan, s.status, ts, ts,
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

