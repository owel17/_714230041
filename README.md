# Portal Informasi Akademik Kampus

Sistem informasi akademik kampus yang dibangun dengan Go Fiber v2, MongoDB, dan Frontend HTML+JS Vanilla.

## 📋 Daftar Modul

### Modul 21: Yudisium & Kelulusan
Modul untuk manajemen pendaftaran yudisium, tracking status, dan daftar wisudawan.

### Modul 22: Inkubator Bisnis & Startup Mahasiswa
Modul untuk manajemen inkubator bisnis, pendaftaran startup, dan log bimbingan mentoring.

## 🛠 Tech Stack

- **Backend**: Go Fiber v2
- **Database**: MongoDB
- **Frontend**: HTML5 + Vanilla JavaScript
- **Styling**: Tailwind CSS (via CDN)
- **Icons**: Font Awesome (via CDN)

## 📁 Struktur Proyek

```
portal-informasi-akademik/
├── model/
│   ├── yudisium.go          # Model data Yudisium
│   └── startup.go           # Model data Startup
├── controller/
│   ├── yudisiumController.go # Handler Yudisium
│   └── startupController.go  # Handler Startup
├── url/
│   ├── yudisiumRoute.go     # Routing Yudisium
│   ├── startupRoute.go      # Routing Startup
│   └── url.go               # Main route registration
├── frontend/
│   ├── yudisium/
│   │   └── index.html       # Halaman Yudisium
│   └── startup/
│       └── index.html       # Halaman Startup
├── helper/                  # Helper functions (internal)
├── config/                  # Configuration files
├── main.go                  # Entry point
├── go.mod                   # Go module dependencies
├── go.sum                   # Go module checksums
└── .env                     # Environment variables
```

## 🚀 Cara Menjalankan

### Prerequisites
- Go 1.21 atau lebih tinggi
- MongoDB
- Web browser modern

### Instalasi

1. Clone repository
```bash
git clone <repository-url>
cd portal-informasi-akademik
```

2. Install dependencies
```bash
go mod download
```

3. Setup environment variables
```bash
cp .env.example .env
# Edit .env sesuai konfigurasi MongoDB Anda
```

4. Jalankan server
```bash
go run main.go
```

5. Akses aplikasi
- Yudisium: `http://localhost:3000/frontend/yudisium/index.html`
- Startup: `http://localhost:3000/frontend/startup/index.html`

## 📚 Modul 21: Yudisium & Kelulusan

### Data Model

```go
type Yudisium struct {
    ID                string    `json:"id"`
    NPM               string    `json:"npm"`
    Nama              string    `json:"nama"`
    SyaratBebasPustaka bool     `json:"syarat_bebas_pustaka"`
    SyaratKeuangan    bool     `json:"syarat_keuangan"`
    Status            string    `json:"status"`        // Pending, Disetujui, Ditolak
    Predikat          string    `json:"predikat"`      // Sangat Baik, Baik, Cukup
    IPK               float64  `json:"ipk"`
    MasaStudi         string    `json:"masa_studi"`
    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}
```

### API Endpoints

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/yudisium` | Ambil semua pengajuan yudisium |
| GET | `/yudisium/:npm` | Ambil status yudisium mahasiswa tertentu |
| POST | `/yudisium` | Tambah pendaftaran yudisium baru |
| PUT | `/yudisium/:id` | Update status verifikasi |
| DELETE | `/yudisium/:id` | Batalkan pengajuan |
| GET | `/kelulusan/wisudawan` | Daftar mahasiswa yang disetujui/lulus |

### Flow Diagram Yudisium

```
┌─────────────┐
│  Mahasiswa  │
└──────┬──────┘
       │
       │ 1. Isi Form Pendaftaran
       ▼
┌─────────────┐
│  Frontend   │
│  (HTML/JS)  │
└──────┬──────┘
       │
       │ 2. POST /yudisium
       ▼
┌─────────────┐
│  Controller │
│  CreateYudisium │
└──────┬──────┘
       │
       │ 3. helper.InsertOneDoc
       ▼
┌─────────────┐
│  MongoDB    │
│  Collection:│
│  yudisium   │
└──────┬──────┘
       │
       │ 4. Status: Pending
       ▼
┌─────────────┐
│  Admin      │
│  Verifikasi │
└──────┬──────┘
       │
       │ 5. PUT /yudisium/:id
       ▼
┌─────────────┐
│  Controller │
│  UpdateYudisium │
└──────┬──────┘
       │
       │ 6. helper.UpdateDoc
       ▼
┌─────────────┐
│  MongoDB    │
│  Status:    │
│  Disetujui/ │
│  Ditolak    │
└─────────────┘
```

### Contoh Request/Response

#### POST /yudisium
**Request:**
```json
{
  "npm": "12345678",
  "nama": "Budi Santoso",
  "ipk": 3.85,
  "masa_studi": "3 tahun 6 bulan",
  "syarat_bebas_pustaka": true,
  "syarat_keuangan": true
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "id": "507f1f77bcf86cd799439011",
    "npm": "12345678",
    "nama": "Budi Santoso",
    "status": "Pending",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

## 📚 Modul 22: Inkubator Bisnis & Startup Mahasiswa

### Data Model

```go
type Startup struct {
    ID                 string    `json:"id"`
    NamaBisnis         string    `json:"nama_bisnis"`
    IdeBisnis          string    `json:"ide_bisnis"`
    Kategori           string    `json:"kategori"`
    AnggotaTim         []string  `json:"anggota_tim"`
    Pendanaan          Pendanaan `json:"pendanaan"`
    ProgressMilestone  []Milestone `json:"progress_milestone"`
    RiwayatMentoring   []Mentoring `json:"riwayat_mentoring"`
    Status             string    `json:"status"`
    CreatedAt          time.Time `json:"created_at"`
    UpdatedAt          time.Time `json:"updated_at"`
}

type Pendanaan struct {
    Diajukan           float64   `json:"diajukan"`
    Diterima           float64   `json:"diterima"`
    SumberDana         string    `json:"sumber_dana"`
    TanggalPengajuan   time.Time `json:"tanggal_pengajuan"`
    TanggalPenerimaan  time.Time `json:"tanggal_penerimaan"`
    Status             string    `json:"status"`
}

type Milestone struct {
    Nama               string    `json:"nama"`
    Deskripsi          string    `json:"deskripsi"`
    TargetDate         time.Time `json:"target_date"`
    Selesai            bool      `json:"selesai"`
    TanggalSelesai     time.Time `json:"tanggal_selesai"`
}

type Mentoring struct {
    Tanggal            time.Time `json:"tanggal"`
    Mentor             string    `json:"mentor"`
    Topik              string    `json:"topik"`
    Catatan            string    `json:"catatan"`
    Status             string    `json:"status"`
}
```

### API Endpoints

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/startup` | Ambil semua data startup |
| GET | `/startup/:id` | Detail profil startup |
| POST | `/startup` | Daftarkan ide bisnis/startup baru |
| PUT | `/startup/:id` | Update profil/progress startup |
| DELETE | `/startup/:id` | Hapus data startup |
| POST | `/startup/pendanaan` | Catat pengajuan/pemberian dana hibah |
| GET | `/startup/mentoring/:id` | Ambil logbook bimbingan |

### Flow Diagram Startup

```
┌─────────────┐
│  Mahasiswa  │
└──────┬──────┘
       │
       │ 1. Daftar Ide Bisnis
       ▼
┌─────────────┐
│  Frontend   │
│  (HTML/JS)  │
└──────┬──────┘
       │
       │ 2. POST /startup
       ▼
┌─────────────┐
│  Controller │
│  CreateStartup │
└──────┬──────┘
       │
       │ 3. helper.InsertOneDoc
       ▼
┌─────────────┐
│  MongoDB    │
│  Collection:│
│  startup    │
└──────┬──────┘
       │
       │ 4. Status: Ide
       ▼
┌─────────────┐
│  Proses     │
│  Inkubasi   │
└──────┬──────┘
       │
       ├─────────────┐
       │             │
       │ 5a. Mentoring│ 5b. Pendanaan
       ▼             ▼
┌─────────────┐ ┌─────────────┐
│  GET /      │ │  POST /     │
│  mentoring/ │ │  pendanaan  │
│  :id        │ └──────┬──────┘
└──────┬──────┘        │
       │               │
       │               ▼
       │        ┌─────────────┐
       │        │  MongoDB    │
       │        │  Update     │
       │        │  Pendanaan  │
       │        └─────────────┘
       │
       ▼
┌─────────────┐
│  MongoDB    │
│  Update     │
│  Milestone  │
│  & Mentoring│
└──────┬──────┘
       │
       │ 6. Status: Lulus
       ▼
┌─────────────┐
│  Showcase   │
│  Startup    │
└─────────────┘
```

### Contoh Request/Response

#### POST /startup
**Request:**
```json
{
  "nama_bisnis": "TechInnovate",
  "ide_bisnis": "Platform edukasi berbasis AI",
  "kategori": "Teknologi",
  "anggota_tim": ["Budi", "Siti", "Ahmad"],
  "pendanaan": {
    "diajukan": 5000000,
    "status": "Pending"
  }
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "id": "507f1f77bcf86cd799439012",
    "nama_bisnis": "TechInnovate",
    "status": "Ide",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

## 🔧 Helper Functions

Proyek ini menggunakan helper functions internal untuk operasi MongoDB:

- `helper.InsertOneDoc(collection string, data interface{}) (interface{}, error)`
- `helper.GetAllDoc(collection string, filter bson.M) ([]interface{}, error)`
- `helper.GetOneDoc(collection string, filter bson.M) (interface{}, error)`
- `helper.UpdateDoc(collection string, filter bson.M, update bson.M) (interface{}, error)`
- `helper.DeleteDoc(collection string, filter bson.M) (interface{}, error)`

## 📝 Format Response JSON

Semua endpoint mengikuti format response standar:

### Sukses
```json
{
  "status": "success",
  "data": { ... }
}
```

### Error
```json
{
  "status": "error",
  "message": "deskripsi error"
}
```

## 🎨 Frontend Features

### Modul Yudisium
- Form pendaftaran yudisium dengan validasi
- Timeline tracking status pengajuan
- Tabel daftar wisudawan
- Filter dan pencarian
- Responsive design dengan Tailwind CSS

### Modul Startup
- Grid layout cards untuk showcase startup
- Filter berdasarkan kategori dan status
- Modal detail startup
- Form pendaftaran inkubasi
- Log bimbingan dengan timeline
- Informasi pendanaan
- Progress milestone tracker

## 🔒 Security Notes

- Pastikan environment variables dikonfigurasi dengan benar
- Validasi input dilakukan di sisi server
- Password dan data sensitif harus di-hash
- Gunakan HTTPS di production

## 📄 License

Proyek ini dibuat untuk keperluan akademik.

## 👥 Contributors

- D4 IT Semester 6 - Pemrograman III

## 📞 Support

Untuk pertanyaan atau masalah, silakan hubungi tim pengembang.
