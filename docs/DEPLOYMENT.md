# Panduan Deployment — 4-Server Production

## Arsitektur

```
                    ┌─────────────────┐
                    │   Server 1      │
                    │ Frontend+Nginx  │
                    │ (SPA + LB)      │
                    └────────┬────────┘
              ┌──────────────┼──────────────┐
              ▼              ▼              │
     ┌─────────────┐  ┌─────────────┐      │
     │  Server 2   │  │  Server 3   │      │
     │ WEB_SERVER_1│  │ WEB_SERVER_2│      │
     └──────┬──────┘  └──────┬──────┘      │
            └──────────────┼──────────────┘
                           ▼
                  ┌─────────────────┐
                  │   Server 4      │
                  │ MySQL + Redis   │
                  └─────────────────┘
```

## Server 4 — Database (MySQL + Redis)

### MySQL

1. Install MySQL 8.0
2. Jalankan `deploy/server4/mysql-init.sql` sebagai root
3. Jalankan `backend/migrations/001_init_schema.sql`
4. Bind hanya ke IP private (bukan 0.0.0.0 publik)
5. Aktifkan firewall: port 3306 hanya dari Server 2 & 3

### Redis

1. Install Redis 7+
2. Salin `deploy/server4/redis.conf` ke `/etc/redis/redis.conf`
3. Ganti `requirepass` dengan password kuat
4. Bind ke IP private
5. Firewall: port 6379 hanya dari Server 2 & 3

## Server 2 & 3 — Backend

Di masing-masing server:

```bash
git clone <repo> && cd UAS-ARKAM/backend
cp ../deploy/server2/.env.example .env   # atau server3
# Edit .env — set DB_HOST, REDIS_HOST ke IP Server 4

docker build -t uas-backend .
docker run -d --name backend --env-file .env -p 8080:8080 uas-backend
```

**Server 2:** `SERVER_NAME=WEB_SERVER_1`  
**Server 3:** `SERVER_NAME=WEB_SERVER_2`

## Server 1 — Frontend + Nginx LB

```bash
cd frontend
docker build --build-arg VITE_API_BASE_URL=/api -t uas-frontend .
```

Edit `deploy/server1/nginx.conf`:
- Ganti `WEB_SERVER_1_HOST` dan `WEB_SERVER_2_HOST` dengan IP private Server 2 & 3

Deploy Nginx:

```bash
# Salin dist ke /usr/share/nginx/html
# Salin nginx.conf ke /etc/nginx/conf.d/default.conf
nginx -t && systemctl reload nginx
```

Atau gunakan container Nginx dengan volume mount untuk SPA + config.

## Security Checklist

- [ ] **Firewall**: Hanya port 80/443 publik di Server 1
- [ ] **MySQL**: User `uas_app` dengan privilege minimal (SELECT/INSERT/UPDATE/DELETE)
- [ ] **Redis**: `requirepass` aktif, bind IP private
- [ ] **Redis**: Disable FLUSHALL, FLUSHDB, CONFIG via `rename-command`
- [ ] **Backend**: Jangan expose port 8080 ke internet — hanya dari Nginx LB
- [ ] **HTTPS**: Pasang TLS certificate (Let's Encrypt) di Nginx
- [ ] **Secrets**: Ganti semua `CHANGE_ME_*` password
- [ ] **CORS**: Set `CORS_ORIGIN` ke domain frontend production
- [ ] **Headers**: X-Frame-Options, X-Content-Type-Options sudah di nginx.conf
- [ ] **Updates**: Patch OS dan dependency secara berkala
- [ ] **Backup**: Jadwalkan backup MySQL harian
- [ ] **Monitoring**: Pantau health endpoint `/api/health` via uptime checker

## Verifikasi Post-Deploy

```bash
curl https://your-domain.com/api/health
curl https://your-domain.com/api/server-info
curl https://your-domain.com/api/dashboard
```

Refresh dashboard frontend — badge infrastruktur harus ONLINE dan request distribution menampilkan kedua backend server.

## Rollback

1. Stop container backend baru: `docker stop backend`
2. Start versi sebelumnya: `docker start backend-previous`
3. Reload Nginx jika config berubah
