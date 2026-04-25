# 📅 Smart Class Schedule Analyzer

Aplikasi web untuk mengelola jadwal kuliah mahasiswa, dibangun dengan Go (Gin + GORM + SQLite).

## 🚀 Instalasi & Menjalankan

### Prasyarat
- Go 1.21 atau lebih baru
- Git

### Langkah-langkah

```bash
# 1. Clone atau buat folder proyek
mkdir smart-class-schedule-analyzer && cd smart-class-schedule-analyzer

# 2. Inisialisasi module Go
go mod init smart-class-schedule-analyzer

# 3. Install semua dependency
go get github.com/gin-gonic/gin@v1.10.0
go get github.com/glebarez/sqlite@v1.11.0
go get gorm.io/gorm@v1.25.12
go mod tidy

# 4. Jalankan server
go run cmd/server/main.go
```

Buka browser: **http://localhost:8080**

---

## 📡 Endpoint API

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | /api/schedules | Ambil semua jadwal |
| POST | /api/schedules | Tambah jadwal baru |
| PUT | /api/schedules/:id | Update jadwal |
| DELETE | /api/schedules/:id | Hapus jadwal |
| GET | /api/schedules/search?keyword= | Cari mata kuliah |
| GET | /api/schedules/conflicts | Deteksi bentrok |
| GET | /api/schedules/sorted | Jadwal terurut |
| GET | /api/schedules/analysis | Ringkasan analisis |

---

## 📤 Contoh Request JSON

### POST /api/schedules
```json
{
  "course_name": "Algoritma & Pemrograman",
  "lecturer": "Dr. Budi Santoso",
  "day": "Senin",
  "start_time": "08:00",
  "end_time": "10:00",
  "room": "GK-301",
  "credit": 3
}
```

### Contoh Response Sukses
```json
{
  "success": true,
  "message": "Jadwal berhasil ditambahkan",
  "data": {
    "id": 1,
    "course_name": "Algoritma & Pemrograman",
    "lecturer": "Dr. Budi Santoso",
    "day": "Senin",
    "start_time": "08:00",
    "end_time": "10:00",
    "room": "GK-301",
    "credit": 3
  }
}
```

### Contoh Response Analysis
```json
{
  "success": true,
  "message": "Ringkasan analisis jadwal",
  "data": {
    "total_schedules": 5,
    "total_credits": 15,
    "total_duration_minutes": 600,
    "busiest_day": "Senin",
    "emptiest_day": "Jumat",
    "longest_course": { "course_name": "Basis Data", ... },
    "shortest_course": { "course_name": "Olahraga", ... },
    "schedules_per_day": { "Senin": 2, "Rabu": 2, "Jumat": 1 }
  }
}
```