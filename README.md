# SIM-Akademik — Backend API (`backend-simak-go`)

REST API untuk **Sistem Informasi Akademik & Manajemen Pengguna (SIM-Akademik)** yang dibangun menggunakan **Golang Native (`net/http`)** tanpa framework berat dan **MySQL 8.x**.

> **Repository Frontend:** [4lifbima/frontend-simak](https://github.com/4lifbima/frontend-simak)

---

## Fitur Utama

- **Autentikasi & Manajemen Akun:** Register, Login, Logout (dengan *in-memory token revocation*), ambil profil aktif, ubah profil, dan ubah password.
- **Dashboard Analitik:** Ringkasan KPI (total data, jumlah aktif, persentase pertumbuhan), grafik tren kumulatif/penambahan dengan filter kategori & periode, distribusi 4 segmen, dan 20 entri terbaru lintas entitas.
- **Pencarian Global:** Pencarian cepat lintas data Mahasiswa, Dosen, dan Staf Administrasi.
- **CRUD Data Master:** Manajemen lengkap **Mahasiswa**, **Dosen**, dan **Staf Administrasi** dengan pencarian (`search`), filter (`status`), pengurutan (`sort` berbasis allowlist), dan `pagination`.
- **Auto-Migrate & Auto-Seed:** Verifikasi tabel otomatis saat startup dan pengisian data contoh (opsional, hanya berjalan ketika tabel masih kosong).
- **Graceful Shutdown:** Penutupan server HTTP secara aman saat menerima sinyal `SIGINT`/`SIGTERM`.

## Keamanan & Standar

- Routing standar library **Go 1.22+** (`http.ServeMux` dengan pattern seperti `GET /api/mahasiswa/{id}`).
- Password di-hash menggunakan `bcrypt.DefaultCost` dan field `password` tidak pernah dikembalikan dalam response JSON (`json:"-"`).
- Autentikasi menggunakan **JWT (HS256)** via header `Authorization: Bearer <token>`, dilengkapi revokasi token saat logout.
- Seluruh query MySQL menggunakan **parameterized query (`?`)** untuk mencegah SQL Injection.
- Middleware **CORS** yang dapat dikonfigurasi melalui environment variable `CORS_ORIGIN`.

## Tech Stack

- **Bahasa:** Go 1.22+
- **HTTP Server:** `net/http` (standard library)
- **Database:** MySQL 8.x (`database/sql` + `github.com/go-sql-driver/mysql`)
- **Auth & Hashing:** `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`

## Struktur Folder

```text
.
├── cmd/api/
│   └── main.go           # Entrypoint server, registrasi route & graceful shutdown
├── config/
│   ├── db.go             # Koneksi MySQL, auto-migrate & auto-seed
│   └── env.go            # Loader file .env & konfigurasi aplikasi
├── database/
│   └── schema.sql        # Skema database MySQL (users, mahasiswa, dosen, staf_administrasi)
├── handlers/
│   ├── auth.go           # Register, login, logout, me, profile, password
│   ├── dashboard.go      # Ringkasan KPI, tren, distribusi & data terbaru
│   ├── dosen.go          # CRUD Data Dosen
│   ├── mahasiswa.go      # CRUD Data Mahasiswa
│   ├── search.go         # Pencarian global lintas tabel
│   └── staf.go           # CRUD Staf Administrasi
├── middleware/
│   ├── auth.go           # Verifikasi JWT & token blacklist
│   └── cors.go           # Pengaturan CORS
├── models/
│   ├── academic.go       # Struct Mahasiswa, Dosen, Staf & Pagination
│   ├── dashboard.go      # Struct response dashboard
│   └── user.go           # Struct User & payload auth
├── utils/
│   ├── hash.go           # Helper bcrypt
│   ├── jwt.go            # Generate/parse JWT & token blacklist
│   ├── response.go       # Helper response JSON konsisten & decoder
│   └── validation.go     # Validasi email, enum, ID, duplikat & pagination
├── .gitignore
├── go.mod
└── go.sum
```

## Prasyarat

- **Go** versi `1.22` atau lebih baru
- **MySQL** versi `8.x` (atau MariaDB yang kompatibel)

## Instalasi & Menjalankan

### 1. Clone Repository

```bash
git clone https://github.com/4lifbima/backend-simak-go.git
cd backend-simak-go
```

### 2. Buat File `.env`

Buat file `.env` di root folder proyek (file `.env` diabaikan oleh `.gitignore`):

```env
PORT=8080
DB_DSN=root:@tcp(127.0.0.1:3306)/sim_akademik?parseTime=true&loc=Local
JWT_SECRET=ganti-dengan-secret-panjang-dan-acak
JWT_EXPIRES_HOURS=24
CORS_ORIGIN=http://localhost:5173
AUTO_MIGRATE=true
AUTO_SEED=true
```

| Variabel | Deskripsi | Default |
|---|---|---|
| `PORT` | Port HTTP server backend | `8080` |
| `DB_DSN` | Connection string MySQL | `root:@tcp(127.0.0.1:3306)/sim_akademik?parseTime=true&loc=Local` |
| `JWT_SECRET` | Secret key untuk menandatangani token JWT | wajib diganti di produksi |
| `JWT_EXPIRES_HOURS` | Masa berlaku token JWT (jam) | `24` |
| `CORS_ORIGIN` | Origin frontend yang diizinkan (pisahkan koma jika lebih dari satu) | `http://localhost:5173` |
| `AUTO_MIGRATE` | Jalankan `CREATE TABLE IF NOT EXISTS` saat startup (`true`/`false`) | `true` |
| `AUTO_SEED` | Isi data awal & akun demo jika tabel masih kosong (`true`/`false`) | `false` |

### 3. Siapkan Database MySQL

Buat database dan impor skema dari `database/schema.sql`:

```bash
mysql -u root < database/schema.sql
```

*(Di Windows PowerShell:)*

```powershell
Get-Content database/schema.sql -Raw | mysql -u root
```

### 4. Jalankan Server

```bash
go mod download
go run ./cmd/api
```

Server akan berjalan di `http://localhost:8080`.

### 5. Build Binary (Opsional)

```bash
# Linux / macOS
go build -o bin/sim-akademik ./cmd/api

# Windows
go build -o bin/sim-akademik.exe ./cmd/api
```

## Akun Demo (Auto-Seed)

Jika `AUTO_SEED=true` dan tabel `users` masih kosong, akun berikut akan dibuat otomatis beserta 15 data mahasiswa, 8 dosen, dan 6 staf administrasi:

- **Email:** `admin@simakademik.ac.id`
- **Password:** `admin123`

## Format Response & Status Code

Seluruh endpoint mengembalikan format JSON yang konsisten:

```json
{
  "success": true,
  "message": "Pesan deskriptif",
  "data": {}
}
```

- `200 OK` / `201 Created` — Permintaan berhasil.
- `400 Bad Request` — Format JSON atau validasi input tidak valid.
- `401 Unauthorized` — Token tidak ada, tidak valid, kedaluwarsa, sudah logout, atau kredensial salah.
- `404 Not Found` — Data dengan ID tersebut tidak ditemukan.
- `409 Conflict` — Data unik duplikat (`email`, `nim`, `nidn`, atau `nip`).
- `500 Internal Server Error` — Kesalahan internal server/database.

## Daftar Endpoint API

### Umum & Autentikasi

| Method | Endpoint | Auth | Deskripsi |
|---|---|---|---|
| `GET` | `/api/health` | Public | Cek status server |
| `POST` | `/api/auth/register` | Public | Registrasi akun baru (`nama`, `email`, `password`, `confirm_password`) |
| `POST` | `/api/auth/login` | Public | Login & dapatkan JWT (`email`, `password`) |
| `POST` | `/api/auth/logout` | Protected | Logout & revokasi token aktif |
| `GET` | `/api/auth/me` | Protected | Ambil profil pengguna aktif |
| `PUT` | `/api/auth/profile` | Protected | Perbarui nama & email pengguna |
| `PUT` | `/api/auth/password` | Protected | Ubah password pengguna |

### Dashboard & Pencarian

| Method | Endpoint | Auth | Query Params | Deskripsi |
|---|---|---|---|---|
| `GET` | `/api/dashboard/summary` | Protected | `category` (`all`/`mahasiswa`/`dosen`/`staf`), `month` (`6m`/`30d`/`YYYY-MM`) | Statistik KPI, tren, distribusi & data terbaru |
| `GET` | `/api/search` | Protected | `q` | Pencarian global lintas mahasiswa, dosen & staf |

### Data Master (CRUD)

Semua endpoint `GET` list mendukung query params: `search`, `status`, `sort`, `page` (default `1`), `limit` (default `10`, maks `100`).

| Method | Endpoint | Auth | Deskripsi |
|---|---|---|---|
| `GET` | `/api/mahasiswa` | Protected | List mahasiswa (`status`: `Aktif`, `Cuti`, `Lulus`) |
| `POST` | `/api/mahasiswa` | Protected | Tambah mahasiswa (`nim`, `nama`, `email`, `jurusan`, `angkatan`, `status`) |
| `GET` | `/api/mahasiswa/{id}` | Protected | Detail mahasiswa |
| `PUT` | `/api/mahasiswa/{id}` | Protected | Perbarui data mahasiswa |
| `DELETE` | `/api/mahasiswa/{id}` | Protected | Hapus data mahasiswa |
| `GET` | `/api/dosen` | Protected | List dosen (`status`: `Aktif`, `Cuti`, `Pensiun`) |
| `POST` | `/api/dosen` | Protected | Tambah dosen (`nidn`, `nama`, `email`, `bidang_keahlian`, `jabatan_fungsional`, `status`) |
| `GET` | `/api/dosen/{id}` | Protected | Detail dosen |
| `PUT` | `/api/dosen/{id}` | Protected | Perbarui data dosen |
| `DELETE` | `/api/dosen/{id}` | Protected | Hapus data dosen |
| `GET` | `/api/staf` | Protected | List staf (`status`: `Aktif`, `Non-Aktif`) |
| `POST` | `/api/staf` | Protected | Tambah staf (`nip`, `nama`, `email`, `unit_kerja`, `jabatan`, `status`) |
| `GET` | `/api/staf/{id}` | Protected | Detail staf |
| `PUT` | `/api/staf/{id}` | Protected | Perbarui data staf |
| `DELETE` | `/api/staf/{id}` | Protected | Hapus data staf |
