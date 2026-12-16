# DevCard QR

**DevCard QR** adalah aplikasi web **Developer Profile Card & QR Code Generator** full-stack yang **dinamis & real-time** (tanpa data hardcode), dibangun dengan **React (TypeScript + Vite)** di frontend, **Go (`net/http` + `go-qrcode`)** di backend, **SQLite (`modernc.org/sqlite`)** sebagai database relasional persisten, serta **Server-Sent Events (SSE)** untuk sinkronisasi real-time lintas browser.

## Fitur Utama

- **100% Dinamis & Real-Time Database (SQLite + SSE)** — tidak ada data profil yang di-hardcode. Semua kartu disimpan ke database SQLite (`devcard.db`), mendukung full CRUD (`Create`, `Read`, `Update`, `Delete`), pencarian SQL & filter tema, penghitung *live views*, serta sinkronisasi real-time otomatis ke semua tab yang terbuka melalui `GET /api/events`.
- **Live Developer Card Studio** — edit profil developer dan tech stack dengan live preview instan.
- **4 Tema Kartu** — `Midnight`, `Cyber Indigo`, `Emerald Ops`, dan `Clean Paper`.
- **Server-Side QR Engine (Go)** — generate QR Code PNG real-time dengan warna sesuai tema, mendukung mode **Profile URL** dan **vCard 3.0 Contact**.
- **Export Lengkap** — download kartu sebagai gambar PNG resolusi tinggi, download QR PNG, dan download file kontak `.vcf`.
- **Shareable Link (`/c/:id`)** — setiap kartu punya URL share publik dengan penghitung view otomatis.
- **CI/CD & DevOps Ready** — multi-stage `Dockerfile` (non-root Alpine image + `HEALTHCHECK`), `docker-compose.yml`, dan GitHub Actions auto-build & push ke Docker Hub.

## Struktur Project

```text
devcard-qr/
├── .github/workflows/
│   └── docker-publish.yml    # GitHub Actions CI/CD build & push ke Docker Hub
├── backend/                  # Go REST API + SQLite DB + SSE Hub + QR Engine
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── handler/          # HTTP routes, SSE /api/events, CORS, SPA fallback, & tests
│   │   ├── model/            # Struct DevCard, RealtimeEvent, validasi, & vCard builder
│   │   ├── qr/               # Generator PNG QR Code dengan custom warna
│   │   ├── realtime/         # In-memory SSE broadcast hub untuk sinkronisasi live
│   │   └── store/            # SQLite database repository (CRUD, search, view counter)
│   ├── go.mod
│   └── go.sum
├── frontend/                 # React + TypeScript + Vite SPA
│   ├── src/
│   │   ├── components/       # CardEditor, CardPreview, LiveDirectory, ShareView
│   │   ├── api.ts
│   │   ├── types.ts
│   │   ├── App.tsx
│   │   └── index.css
│   ├── package.json
│   └── vite.config.ts
├── Dockerfile                # Multi-stage build (Node -> Go -> Alpine)
├── docker-compose.yml
└── README.md
```

## API Endpoints (Backend Go)

| Method | Endpoint | Deskripsi |
| ------ | -------- | --------- |
| `GET` | `/api/health` | Status kesehatan service, database (`sqlite`), jumlah client SSE aktif, dan total kartu |
| `GET` | `/api/events` | Stream **Server-Sent Events (SSE)** untuk sinkronisasi real-time (`card.created`, `card.updated`, `card.deleted`, `card.viewed`) |
| `GET` | `/api/cards?q=&theme=` | Query kartu secara dinamis dari SQLite dengan pencarian & filter tema |
| `POST` | `/api/cards` | Simpan kartu baru ke SQLite & broadcast event real-time |
| `GET` | `/api/cards/{id}` | Ambil detail kartu berdasarkan `id` |
| `PUT` | `/api/cards/{id}` | Update kartu di SQLite & broadcast event real-time |
| `POST` | `/api/cards/{id}/view` | Tambah hitungan view secara atomik di SQLite & broadcast real-time |
| `DELETE` | `/api/cards/{id}` | Hapus kartu dari SQLite & broadcast event real-time |
| `GET` / `POST` | `/api/qr` | Generate QR code PNG (`format=png` atau `format=base64`) |
| `POST` | `/api/vcard` | Generate & download file kontak `.vcf` |

---

## Menjalankan Secara Lokal (Development)

### 1. Jalankan Backend Go

```bash
cd backend
go run ./cmd/server
```

Backend berjalan di `http://localhost:8080` dan otomatis membuat database SQLite di `backend/data/devcard.db`.

### 2. Jalankan Frontend React (Terminal baru)

```bash
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:5173` (otomatis proxy `/api` ke `http://localhost:8080`).

### 3. Menjalankan Unit Test Backend

```bash
cd backend
go test -v ./...
```

---

## CI/CD GitHub Actions & Docker Hub

Workflow [`.github/workflows/docker-publish.yml`](.github/workflows/docker-publish.yml) otomatis melakukan build multi-stage Docker image dan push ke Docker Hub (`<username>/devcard-qr:latest` dan tag `<commit-sha>`) setiap kali ada push ke branch `main`, atau bisa dijalankan manual lewat tab **Actions -> Build and Push Docker Image -> Run workflow**.

### 1. Setup GitHub Secrets

Di repository GitHub kamu, buka **Settings -> Secrets and variables -> Actions -> New repository secret**, lalu tambahkan dua secret berikut:

| Secret Name | Nilai |
| ----------- | ----- |
| `DOCKERHUB_USERNAME` | Username Docker Hub kamu (huruf kecil semua, contoh: `glenrejeki`) |
| `DOCKERHUB_TOKEN` | Personal Access Token (PAT) dari Docker Hub (**Account Settings -> Personal access tokens -> Generate new token** dengan izin *Read & Write*) |

### 2. Pull & Jalankan Image dari Docker Hub

Ganti `<username>` dengan username Docker Hub kamu:

```bash
# Pull image terbaru dari Docker Hub
docker pull <username>/devcard-qr:latest

# Jalankan container dengan persistent volume untuk database SQLite
docker run -d \
  --name devcard-qr \
  -p 8080:8080 \
  -v devcard-data:/app/data \
  <username>/devcard-qr:latest
```

Buka `http://localhost:8080` di browser (atau cek health endpoint di `http://localhost:8080/api/health`).

### 3. Menjalankan Lokal dengan Docker Compose

```bash
docker compose up --build -d
```
