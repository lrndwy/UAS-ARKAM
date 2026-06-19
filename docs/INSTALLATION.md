# Panduan Instalasi — Development Lokal

## Prasyarat

- Go 1.22+
- Node.js 20+
- MySQL 8.0+ (eksternal, **bukan** Docker)
- Redis 7+ (eksternal, **bukan** Docker)

## 1. Setup Database

```bash
mysql -u root -p < backend/migrations/001_init_schema.sql
```

Ini membuat database `uas_arkam`, tabel, dan data seed.

## 2. Setup Redis

Pastikan Redis berjalan di `localhost:6379`:

```bash
redis-cli ping
# PONG
```

## 3. Backend

```bash
cd backend
cp .env.example .env
# Edit .env sesuai kredensial MySQL/Redis Anda

go mod download
go run ./cmd/server
```

Server berjalan di `http://localhost:8080`.

Verifikasi:

```bash
curl http://localhost:8080/api/health
```

## 4. Frontend

```bash
cd frontend
cp .env.example .env.development
npm install
npm run dev
```

Buka `http://localhost:5173`.

Variabel `VITE_API_BASE_URL=http://localhost:8080/api` mengarahkan request ke backend lokal.

## 5. Build Verification

```bash
# Backend
cd backend && go build ./...

# Frontend
cd frontend && npm run build
```

## 6. Docker Compose (Opsional)

Menjalankan 2 instance backend + frontend. MySQL/Redis tetap eksternal:

```bash
# Konfigurasi backend/.env dengan DB_HOST=host.docker.internal
docker compose -f docker-compose.dev.yml up --build
```

- Frontend: `http://localhost:5173`
- Backend 1: `http://localhost:8081`
- Backend 2: `http://localhost:8082`

## Troubleshooting

| Masalah | Solusi |
|---------|--------|
| `connect mysql` error | Pastikan MySQL running dan kredensial `.env` benar |
| `connect redis` error | Pastikan Redis running di host/port yang dikonfigurasi |
| CORS error | Set `CORS_ORIGIN=http://localhost:5173` di backend `.env` |
| Dashboard kosong | Akses beberapa endpoint API dulu untuk mengisi request logs |
