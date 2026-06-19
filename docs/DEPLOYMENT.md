# Panduan Deployment — 4-Server Production

Panduan ini menjelaskan langkah demi langkah deploy **Infrastructure Monitoring Dashboard** pada arsitektur 4 server. Semua command ditulis untuk **Ubuntu 22.04 / 24.04 LTS**. Sesuaikan IP dan password dengan environment Anda.

---

## Daftar Isi

1. [Ringkasan Arsitektur](#1-ringkasan-arsitektur)
2. [Persiapan Server & IP](#2-persiapan-server--ip)
3. [Setup Dasar (Semua Server)](#3-setup-dasar-semua-server)
4. [Server 4 — MySQL & Redis](#4-server-4--mysql--redis)
5. [Server 2 & 3 — Backend (Docker + Apache)](#5-server-2--3--backend-docker--apache)
6. [Server 1 — Frontend & Nginx Load Balancer](#6-server-1--frontend--nginx-load-balancer)
7. [HTTPS dengan Let's Encrypt (Opsional)](#7-https-dengan-lets-encrypt-opsional)
8. [Verifikasi Post-Deploy](#8-verifikasi-post-deploy)
9. [Security Checklist](#9-security-checklist)
10. [Rollback](#10-rollback)
11. [Troubleshooting](#11-troubleshooting)
12. [Panduan Pengujian Keamanan (Praktikum UAS)](#12-panduan-pengujian-keamanan-praktikum-uas)

---

## 1. Ringkasan Arsitektur

```
                    ┌─────────────────┐
                    │   Server 1      │
                    │ Frontend+Nginx  │
                    │ (SPA + LB)      │
                    │ Port: 80/443    │
                    └────────┬────────┘
              ┌──────────────┼──────────────┐
              ▼              ▼              │
     ┌─────────────┐  ┌─────────────┐       │
     │  Server 2   │  │  Server 3   │       │
     │ WEB_SERVER_1│  │ WEB_SERVER_2│       │
     │ Apache :80  │  │ Apache :80  │       │
     │  └─Docker   │  │  └─Docker   │       │
     │    :8080    │  │    :8080    │       │
     └──────┬──────┘  └──────┬──────┘       │
            └────────────────┼──────────────┘
                             ▼
                    ┌─────────────────┐
                    │   Server 4      │
                    │ MySQL + Redis   │
                    │ Port: 3306/6379 │
                    └─────────────────┘
```

| Server | Peran | Software yang Diinstall |
|--------|-------|-------------------------|
| **Server 1** | Frontend + Load Balancer + **Security Stack** | Git, Node.js 20, Nginx, ModSecurity, Fail2ban, Suricata, security-collector |
| **Server 2** | Backend Instance 1 | Git, Docker, **Apache 2** (reverse proxy) |
| **Server 3** | Backend Instance 2 | Git, Docker, **Apache 2** (reverse proxy) |
| **Server 4** | Database & Cache | MySQL 8, Redis 7 |

**Alur request API:**
```
Browser → Nginx (Server 1) → Apache (Server 2/3 :80) → Go/Gin Docker (127.0.0.1:8080) → MySQL/Redis (Server 4)
```

Container Go **tidak** diexpose langsung ke jaringan. Hanya Apache di port 80 yang menerima traffic dari Nginx LB.

**Urutan deploy yang disarankan:** Server 4 → Server 2 & 3 (parallel) → Server 1

---

## 2. Persiapan Server & IP

Catat IP setiap server sebelum mulai. Contoh:

| Server | Hostname | IP Private | IP Public |
|--------|----------|------------|-----------|
| Server 1 | `fe-lb` | `10.0.0.1` | `203.0.113.10` |
| Server 2 | `backend-1` | `10.0.0.2` | — |
| Server 3 | `backend-3` | `10.0.0.3` | — |
| Server 4 | `db-cache` | `10.0.0.4` | — |

> **Tips:** Backend (Server 2 & 3) sebaiknya **tidak** punya IP public. Hanya Server 1 yang diakses dari internet.

Buat password kuat dan catat:

```bash
# Generate password acak (jalankan di laptop lokal)
openssl rand -base64 24   # untuk MySQL uas_app
openssl rand -base64 24   # untuk Redis requirepass
```

---

## 3. Setup Dasar (Semua Server)

Jalankan di **setiap server** (Server 1–4):

```bash
# Login sebagai root atau user dengan sudo
sudo apt update && sudo apt upgrade -y

# Install utilitas dasar
sudo apt install -y curl wget git unzip ufw

# Set timezone (sesuaikan)
sudo timedatectl set-timezone Asia/Jakarta

# Buat user deploy (opsional, disarankan)
sudo adduser deploy
sudo usermod -aG sudo deploy

# Login sebagai user deploy
su - deploy
```

Aktifkan firewall dasar di **Server 1**:

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
sudo ufw status
```

Aktifkan firewall dasar di **Server 2 & 3**:

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
# Port 80 (Apache) hanya dari Server 1 — ganti IP Server 1
sudo ufw allow from 10.0.0.1 to any port 80 proto tcp
sudo ufw enable
sudo ufw status
```

> Port **8080** (Docker Go) **tidak** dibuka ke firewall. Container hanya bind ke `127.0.0.1:8080` sehingga hanya Apache yang bisa mengaksesnya.

Aktifkan firewall dasar di **Server 4**:

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
# MySQL & Redis hanya dari Server 2 & 3
sudo ufw allow from 10.0.0.2 to any port 3306 proto tcp
sudo ufw allow from 10.0.0.3 to any port 3306 proto tcp
sudo ufw allow from 10.0.0.2 to any port 6379 proto tcp
sudo ufw allow from 10.0.0.3 to any port 6379 proto tcp
sudo ufw enable
sudo ufw status
```

---

## 4. Server 4 — MySQL & Redis

SSH ke Server 4:

```bash
ssh deploy@10.0.0.4
```

### 4.1 Install MySQL 8.0

```bash
# Install MySQL Server
sudo apt install -y mysql-server

# Cek versi & status
mysql --version
sudo systemctl status mysql
sudo systemctl enable mysql
```

Amankan instalasi MySQL:

```bash
sudo mysql_secure_installation
```

Jawaban yang disarankan:
- VALIDATE PASSWORD component: **Y** (Medium)
- Remove anonymous users: **Y**
- Disallow root login remotely: **Y**
- Remove test database: **Y**
- Reload privilege tables: **Y**

Login sebagai root MySQL:

```bash
sudo mysql -u root -p
```

### 4.2 Buat Database & User Aplikasi

Clone repository (atau salin file SQL via scp):

```bash
cd ~
git clone https://github.com/lrndwy/UAS-ARKAM.git
cd UAS-ARKAM
```

Jalankan script init user & database:

```bash
# Edit password di file sebelum dijalankan
nano deploy/server4/mysql-init.sql
# Ganti CHANGE_ME_STRONG_PASSWORD dengan password MySQL yang kuat

sudo mysql -u root -p < deploy/server4/mysql-init.sql
```

Isi `deploy/server4/mysql-init.sql` akan membuat:
- Database: `uas_arkam`
- User: `uas_app` dengan privilege SELECT/INSERT/UPDATE/DELETE

Jalankan migration schema + seed data:

```bash
sudo mysql -u root -p uas_arkam < backend/migrations/001_init_schema.sql
sudo mysql -u root -p uas_arkam < backend/migrations/002_security_events.sql
```

Verifikasi tabel:

```bash
mysql -u uas_app -p -e "USE uas_arkam; SHOW TABLES;"
```

Output yang diharapkan:

```
+---------------------+
| Tables_in_uas_arkam |
+---------------------+
| categories          |
| products            |
| request_logs        |
| suppliers           |
| transactions        |
+---------------------+
```

### 4.3 Konfigurasi MySQL (Bind & Keamanan)

Edit konfigurasi MySQL:

```bash
sudo nano /etc/mysql/mysql.conf.d/mysqld.cnf
```

Pastikan baris berikut (bind ke IP private Server 4):

```ini
[mysqld]
bind-address = 10.0.0.4
max_connections = 200
character-set-server = utf8mb4
collation-server = utf8mb4_unicode_ci
```

Restart MySQL:

```bash
sudo systemctl restart mysql
sudo systemctl status mysql
```

Test koneksi dari Server 2 (jalankan di Server 2, bukan Server 4):

```bash
# Di Server 2
sudo apt install -y mysql-client
mysql -h 10.0.0.4 -u uas_app -p -e "SELECT 1;"
```

### 4.4 Install Redis 7

```bash
# Di Server 4
sudo apt install -y redis-server

redis-server --version
sudo systemctl status redis-server
```

Backup config default lalu salin config project:

```bash
sudo cp /etc/redis/redis.conf /etc/redis/redis.conf.bak
sudo cp ~/UAS-ARKAM/deploy/server4/redis.conf /etc/redis/redis.conf
```

Edit password Redis:

```bash
sudo nano /etc/redis/redis.conf
```

Ubah baris berikut:

```ini
bind 10.0.0.4
requirepass GANTI_DENGAN_PASSWORD_KUAT
protected-mode yes
```

Restart Redis:

```bash
sudo systemctl restart redis-server
sudo systemctl enable redis-server
sudo systemctl status redis-server
```

Test Redis lokal:

```bash
redis-cli -a 'GANTI_DENGAN_PASSWORD_KUAT' ping
# Output: PONG
```

Test Redis dari Server 2 (jalankan di Server 2):

```bash
# Di Server 2
sudo apt install -y redis-tools
redis-cli -h 10.0.0.4 -a 'GANTI_DENGAN_PASSWORD_KUAT' ping
# Output: PONG
```

---

## 5. Server 2 & 3 — Backend (Docker + Apache)

Deploy identik di kedua server. Perbedaan hanya `SERVER_NAME` dan file `.env`.

**Arsitektur per server backend:**

```
Nginx LB (Server 1)
       │
       ▼
  Apache :80  ←── entry point, hanya port ini yang diakses dari luar
       │
       ▼ proxy_pass
  Docker Go/Gin :8080  ←── bind 127.0.0.1 saja (localhost)
       │
       ▼
  MySQL + Redis (Server 4)
```

### 5.1 Install Docker

Jalankan di **Server 2** dan **Server 3**:

```bash
# Hapus versi lama (jika ada)
sudo apt remove -y docker docker-engine docker.io containerd runc 2>/dev/null

# Install dependency
sudo apt install -y ca-certificates curl gnupg

# Tambah GPG key Docker
sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
sudo chmod a+r /etc/apt/keyrings/docker.gpg

# Tambah repository Docker
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# Install Docker Engine
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# Tambah user ke group docker
sudo usermod -aG docker $USER
newgrp docker

# Verifikasi
docker --version
docker run hello-world
sudo systemctl enable docker
sudo systemctl status docker
```

### 5.2 Install Apache 2

Jalankan di **Server 2** dan **Server 3**:

```bash
sudo apt install -y apache2

# Aktifkan modul yang diperlukan untuk reverse proxy & WebSocket
sudo a2enmod proxy
sudo a2enmod proxy_http
sudo a2enmod proxy_wstunnel
sudo a2enmod headers
sudo a2enmod rewrite

# Nonaktifkan default site (opsional)
sudo a2dissite 000-default.conf

sudo systemctl enable apache2
sudo systemctl start apache2
sudo systemctl status apache2
```

Verifikasi modul aktif:

```bash
apache2ctl -M | grep -E 'proxy|headers|rewrite'
```

Output yang diharapkan (minimal):

```
 headers_module (shared)
 proxy_module (shared)
 proxy_http_module (shared)
 proxy_wstunnel_module (shared)
 rewrite_module (shared)
```

### 5.3 Clone Repository & Setup Environment

**Di Server 2:**

```bash
cd ~
git clone https://github.com/lrndwy/UAS-ARKAM.git
cd UAS-ARKAM/backend

cp ../deploy/server2/.env.example .env
nano .env
```

Isi `.env` Server 2:

```env
PORT=8080
SERVER_NAME=WEB_SERVER_1
DB_HOST=10.0.0.4
DB_PORT=3306
DB_NAME=uas_arkam
DB_USER=uas_app
DB_PASSWORD=password_mysql_anda
REDIS_HOST=10.0.0.4
REDIS_PORT=6379
REDIS_PASSWORD=password_redis_anda
CACHE_TTL_SECONDS=300
CORS_ORIGIN=http://203.0.113.10
```

**Di Server 3:**

```bash
cd ~
git clone https://github.com/lrndwy/UAS-ARKAM.git
cd UAS-ARKAM/backend

cp ../deploy/server3/.env.example .env
nano .env
```

Isi `.env` Server 3 (hanya beda `SERVER_NAME`):

```env
PORT=8080
SERVER_NAME=WEB_SERVER_2
DB_HOST=10.0.0.4
DB_PORT=3306
DB_NAME=uas_arkam
DB_USER=uas_app
DB_PASSWORD=password_mysql_anda
REDIS_HOST=10.0.0.4
REDIS_PORT=6379
REDIS_PASSWORD=password_redis_anda
CACHE_TTL_SECONDS=300
CORS_ORIGIN=http://203.0.113.10
```

> `CORS_ORIGIN` diisi dengan URL/domain **Server 1** (frontend).

### 5.4 Build & Run Container Backend

Jalankan di **Server 2** dan **Server 3**:

```bash
cd ~/UAS-ARKAM/backend

# Build image
docker build -t uas-backend:latest .

# Stop container lama jika ada
docker stop backend 2>/dev/null
docker rm backend 2>/dev/null

# Run container — bind HANYA ke localhost (tidak exposed ke jaringan)
docker run -d \
  --name backend \
  --restart unless-stopped \
  --env-file .env \
  -p 127.0.0.1:8080:8080 \
  uas-backend:latest

# Cek log
docker logs -f backend
```

Verifikasi container (langsung ke Go, belum lewat Apache):

```bash
curl http://127.0.0.1:8080/api/health
```

Output yang diharapkan:

```json
{"backend":"ONLINE","mysql":"ONLINE","redis":"ONLINE"}
```

### 5.5 Konfigurasi Apache Reverse Proxy

Salin config dari repository:

```bash
sudo cp ~/UAS-ARKAM/deploy/backend/apache.conf /etc/apache2/sites-available/uas-backend.conf
```

Aktifkan site:

```bash
sudo a2ensite uas-backend.conf
sudo apache2ctl configtest
sudo systemctl reload apache2
sudo systemctl status apache2
```

Isi file `deploy/backend/apache.conf`:

- `ProxyPass /api/dashboard/ws` → WebSocket dashboard realtime
- `ProxyPass /api` → REST API ke Docker `127.0.0.1:8080`
- Security headers (X-Frame-Options, dll.)

Verifikasi melalui **Apache** (port 80):

```bash
curl http://localhost/api/health
curl http://localhost/api/server-info
```

Test dari **Server 1** (traffic seperti production):

```bash
# Di Server 1 — Apache backend di port 80
curl http://10.0.0.2/api/health
curl http://10.0.0.3/api/health
```

### 5.6 Update Backend (Deploy Ulang)

```bash
cd ~/UAS-ARKAM
git pull origin main

cd backend
docker build -t uas-backend:latest .

docker stop backend
docker rm backend

docker run -d \
  --name backend \
  --restart unless-stopped \
  --env-file .env \
  -p 127.0.0.1:8080:8080 \
  uas-backend:latest

# Apache tidak perlu restart kecuali config berubah
sudo systemctl reload apache2
```

### 5.7 Rollback Apache Config (Server 2 & 3)

```bash
sudo cp /etc/apache2/sites-available/uas-backend.conf /etc/apache2/sites-available/uas-backend.conf.bak
sudo a2dissite uas-backend.conf
sudo a2ensite 000-default.conf   # jika perlu
sudo apache2ctl configtest
sudo systemctl reload apache2
```

---

## 6. Server 1 — Frontend & Nginx Load Balancer

SSH ke Server 1:

```bash
ssh deploy@203.0.113.10
```

### 6.1 Install Node.js 20 (untuk build frontend)

> **Penting:** Vite 8 membutuhkan **Node.js 20.19+** atau **22.12+**. Ubuntu default (`apt install nodejs`) biasanya masih **v18** — build akan gagal.

Cek versi Node saat ini:

```bash
node --version
# Jika v18.x atau lebih rendah → upgrade wajib
```

Upgrade / install Node.js 20 via NodeSource:

```bash
# Hapus Node.js bawaan Ubuntu (jika ada)
sudo apt remove -y nodejs npm 2>/dev/null
sudo apt autoremove -y

# Install Node.js 20 LTS
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt update
sudo apt install -y nodejs

node --version   # harus v20.19.x atau lebih baru
npm --version
```

Jika `node --version` masih v18, logout/login ulang atau buka terminal baru, lalu cek lagi dengan `which node`.

### 6.2 Install Nginx

```bash
sudo apt install -y nginx
sudo systemctl enable nginx
sudo systemctl start nginx
sudo systemctl status nginx
```

### 6.3 Clone & Build Frontend

```bash
cd ~
git clone https://github.com/lrndwy/UAS-ARKAM.git
cd UAS-ARKAM/frontend

# Install dependency
npm ci

# Build production — API via Nginx proxy same-origin
VITE_API_BASE_URL=/api npm run build
```

Hasil build ada di folder `dist/`.

**Alternatif build via Docker** (jika tidak ingin install Node.js):

```bash
cd ~/UAS-ARKAM/frontend

docker build --build-arg VITE_API_BASE_URL=/api -t uas-frontend-build .

# Salin dist dari container
docker create --name fe-tmp uas-frontend-build
docker cp fe-tmp:/usr/share/nginx/html ./dist-from-docker
docker rm fe-tmp

sudo mkdir -p /usr/share/nginx/html
sudo cp -r dist-from-docker/* /usr/share/nginx/html/
```

### 6.4 Deploy Static Files

```bash
sudo mkdir -p /usr/share/nginx/html
sudo rm -rf /var/www/html/*
sudo cp -r ~/UAS-ARKAM/frontend/dist/* /var/www/html/
sudo chown -R www-data:www-data /var/www/html
```

### 6.5 Konfigurasi Nginx Load Balancer

Salin dan edit config:

```bash
sudo cp ~/UAS-ARKAM/deploy/server1/nginx.conf /etc/nginx/sites-available/infra-dashboard
sudo nano /etc/nginx/sites-available/infra-dashboard
```

Ganti placeholder upstream dengan IP private Server 2 & 3 — **port 80 (Apache)**:

```nginx
upstream backend_pool {
    least_conn;
    server 10.0.0.2:80 max_fails=3 fail_timeout=30s;
    server 10.0.0.3:80 max_fails=3 fail_timeout=30s;
}
```

> Nginx LB mem-forward ke **Apache** di backend server, bukan langsung ke Docker port 8080.

Aktifkan site dan nonaktifkan default:

```bash
sudo ln -sf /etc/nginx/sites-available/infra-dashboard /etc/nginx/sites-enabled/
sudo rm -f /etc/nginx/sites-enabled/default

# Test config
sudo nginx -t

# Reload Nginx
sudo systemctl reload nginx
sudo systemctl status nginx
```

### 6.6 Verifikasi Nginx Proxy

```bash
# Health via load balancer
curl http://localhost/api/health

# Server info — refresh beberapa kali, server_name akan berganti
curl http://localhost/api/server-info
curl http://localhost/api/server-info
curl http://localhost/api/server-info

# Dashboard data
curl http://localhost/api/dashboard
```

Buka browser:

```
http://203.0.113.10
```

Dashboard harus tampil dengan tema dark mode. Refresh halaman beberapa kali — card **Current Server** akan berganti antara `WEB_SERVER_1` dan `WEB_SERVER_2`.

---

## 6.7 ModSecurity WAF (Server 1)

ModSecurity melindungi Nginx dari serangan HTTP (SQLi, XSS, path traversal, scanner).

### Install ModSecurity + OWASP CRS

```bash
# Di Server 1
sudo apt install -y libnginx-mod-http-modsecurity git

sudo mkdir -p /etc/nginx/modsecurity/crs
sudo cp ~/UAS-ARKAM/deploy/server1/modsecurity/main.conf /etc/nginx/modsecurity/main.conf
sudo cp ~/UAS-ARKAM/deploy/server1/modsecurity/crs-setup.conf /etc/nginx/modsecurity/crs/crs-setup.conf

# Clone OWASP Core Rule Set
sudo git clone --depth 1 https://github.com/coreruleset/coreruleset.git /etc/nginx/modsecurity/crs-tmp
sudo cp -r /etc/nginx/modsecurity/crs-tmp/rules /etc/nginx/modsecurity/crs/
sudo cp /etc/nginx/modsecurity/crs-tmp/crs-setup.conf.example /etc/nginx/modsecurity/crs/crs-setup.conf
sudo rm -rf /etc/nginx/modsecurity/crs-tmp

# Buat audit log
sudo touch /var/log/nginx/modsec_audit.log
sudo chown www-data:adm /var/log/nginx/modsec_audit.log
```

Pastikan [`deploy/server1/nginx.conf`](deploy/server1/nginx.conf) sudah memuat:

```nginx
modsecurity on;
modsecurity_rules_file /etc/nginx/modsecurity/main.conf;
```

Reload Nginx:

```bash
sudo cp ~/UAS-ARKAM/deploy/server1/nginx.conf /etc/nginx/sites-available/infra-dashboard
sudo nginx -t && sudo systemctl reload nginx
```

### Test WAF

```bash
# SQL injection — harus diblokir (403)
curl -i "http://localhost/api/categories?id=1' OR '1'='1"

# Cek audit log
sudo tail -5 /var/log/nginx/modsec_audit.log
```

---

## 6.8 Fail2ban — Perlindungan SSH & WAF (Server 1)

```bash
sudo apt install -y fail2ban

sudo cp ~/UAS-ARKAM/deploy/server1/fail2ban/jail.local /etc/fail2ban/jail.local
sudo cp ~/UAS-ARKAM/deploy/server1/fail2ban/filter.d/nginx-modsecurity.conf /etc/fail2ban/filter.d/
# JANGAN copy sshd.local — gunakan filter sshd bawaan Ubuntu

sudo systemctl enable fail2ban
sudo systemctl restart fail2ban
sudo fail2ban-client -t
sudo fail2ban-client status
sudo fail2ban-client status sshd
sudo fail2ban-client status nginx-modsecurity
```

**Jails aktif:**
- `sshd` — ban IP setelah 3 gagal login SSH (`backend = systemd`)
- `nginx-modsecurity` — ban IP yang berulang kali trigger WAF

> Jika Fail2ban gagal dengan `maximum recursion depth exceeded`, hapus `/etc/fail2ban/filter.d/sshd.local` dan pastikan jail `sshd` memakai filter bawaan.

---

## 6.9 Suricata IDS + IPS (Server 1)

```bash
sudo apt install -y suricata jq

# Salin rules lokal
sudo cp ~/UAS-ARKAM/deploy/server1/suricata/rules/local.rules /etc/suricata/rules/local.rules

# Edit interface di suricata.yaml (ganti eth0 jika perlu)
sudo nano /etc/suricata/suricata.yaml
# Pastikan HOME_NET = subnet Anda, eve.json enabled

sudo suricata-update
sudo systemctl enable suricata
sudo systemctl restart suricata
sudo systemctl status suricata
```

**Mode lab UAS:**
- **IDS** — alert dicatat di `/var/log/suricata/eve.json`
- **IPS** — rule `drop` di `local.rules` memblokir scanner UA (nikto, gobuster, sqlmap)

Monitor log:

```bash
sudo tail -f /var/log/suricata/eve.json | jq 'select(.event_type=="alert")'
```

---

## 6.10 Security Collector & Ingest API (Server 1)

Collector di Server 1 membaca log WAF/Fail2ban/Suricata dan mengirim ke backend via API.

### Setup Backend Ingest Key

Di **Server 2 & 3**, tambahkan ke `.env` backend:

```env
SECURITY_INGEST_KEY=GANTI_DENGAN_KEY_KUAT
```

Generate key:

```bash
openssl rand -hex 32
```

Restart container backend setelah update `.env`.

### Install Collector

```bash
# Di Server 1
sudo apt install -y jq curl

sudo mkdir -p /opt/security-collector /var/lib/security-collector
sudo cp ~/UAS-ARKAM/deploy/server1/security-collector/collector.sh /opt/security-collector/
sudo cp ~/UAS-ARKAM/deploy/server1/security-collector/collector.env.example /opt/security-collector/collector.env
sudo chmod +x /opt/security-collector/collector.sh

sudo nano /opt/security-collector/collector.env
# Set INGEST_KEY sama dengan SECURITY_INGEST_KEY di backend

sudo cp ~/UAS-ARKAM/deploy/server1/security-collector/security-collector.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable security-collector
sudo systemctl start security-collector
sudo systemctl status security-collector
```

### Verifikasi Ingest

```bash
# Test manual ingest
curl -X POST http://127.0.0.1/api/security/ingest \
  -H "Content-Type: application/json" \
  -H "X-Ingest-Key: GANTI_DENGAN_KEY_KUAT" \
  -d '{"events":[{"source":"WAF","event_type":"TEST","severity":"LOW","source_ip":"127.0.0.1","message":"Manual test"}]}'
```

Buka halaman Security di browser: `http://203.0.113.10/security`

---

## 7. HTTPS dengan Let's Encrypt (Opsional)

Disarankan untuk production dan security testing UAS.

```bash
# Di Server 1
sudo apt install -y certbot python3-certbot-nginx

# Ganti domain Anda
sudo certbot --nginx -d dashboard.example.com

# Auto-renewal test
sudo certbot renew --dry-run
```

Setelah HTTPS aktif, update `CORS_ORIGIN` di `.env` Server 2 & 3:

```env
CORS_ORIGIN=https://dashboard.example.com
```

Lalu restart backend container:

```bash
# Di Server 2 & 3
docker restart backend
sudo systemctl reload apache2
```

---

## 8. Verifikasi Post-Deploy

### 8.1 Checklist Fungsional

```bash
# 1. Health check
curl -s http://203.0.113.10/api/health | jq .

# 2. Server info (jalankan 5x, harus ada variasi server)
for i in {1..5}; do curl -s http://203.0.113.10/api/server-info; echo; done

# 3. CRUD test — categories
curl -s http://203.0.113.10/api/categories | jq .

# 4. Cache test — request pertama MISS, kedua HIT
curl -s http://203.0.113.10/api/categories > /dev/null
curl -s http://203.0.113.10/api/categories > /dev/null
curl -s http://203.0.113.10/api/dashboard | jq '.stats.cache_hits, .stats.cache_misses'
```

### 8.2 Verifikasi di Browser

| Fitur | Cara Test | Hasil yang Diharapkan |
|-------|-----------|----------------------|
| Infrastructure Status | Buka Dashboard | Backend, MySQL, Redis badge **ONLINE** |
| Current Server | Refresh halaman 5–10x | Berganti `WEB_SERVER_1` / `WEB_SERVER_2` |
| Request Distribution | Lihat pie chart | Kedua server terisi |
| Cache Hit Ratio | Buka halaman CRUD lalu kembali ke Dashboard | Ratio naik setelah request berulang |
| CRUD | Tambah/edit/hapus Category | Data tersimpan & tampil di tabel |

### 8.3 Verifikasi Load Balancer Nginx

```bash
# Cek upstream status
sudo nginx -T | grep upstream -A5

# Monitor access log
sudo tail -f /var/log/nginx/access.log
```

---

## 9. Security Checklist

Centang setiap item setelah deploy:

- [ ] **Firewall Server 1** — Hanya port 22, 80, 443 terbuka ke public
- [ ] **Firewall Server 2 & 3** — Port **80 (Apache)** hanya dari IP Server 1; port 8080 **tidak** exposed
- [ ] **Apache Server 2 & 3** — Reverse proxy aktif, modul `proxy_wstunnel` enabled untuk WebSocket
- [ ] **Docker backend** — Bind `127.0.0.1:8080` saja, tidak `-p 8080:8080` ke semua interface
- [ ] **Firewall Server 4** — Port 3306 & 6379 hanya dari IP Server 2 & 3
- [ ] **MySQL** — User `uas_app` privilege minimal (SELECT/INSERT/UPDATE/DELETE)
- [ ] **MySQL** — Root login remote disabled
- [ ] **Redis** — `requirepass` aktif
- [ ] **Redis** — FLUSHALL, FLUSHDB, CONFIG di-rename/disable
- [ ] **Backend** — Go/Gin hanya accessible via Apache localhost proxy, bukan langsung dari jaringan
- [ ] **HTTPS** — TLS certificate terpasang (Let's Encrypt)
- [ ] **Secrets** — Semua `CHANGE_ME_*` sudah diganti
- [ ] **CORS** — `CORS_ORIGIN` mengarah ke domain production
- [ ] **ModSecurity WAF** — CRS aktif, audit log `/var/log/nginx/modsec_audit.log`
- [ ] **Fail2ban** — Jails `sshd` dan `nginx-modsecurity` enabled
- [ ] **Suricata** — Service running, `eve.json` logging aktif
- [ ] **Security collector** — systemd active, ingest key match backend
- [ ] **Ingest ACL** — `/api/security/ingest` hanya dari 127.0.0.1
- [ ] **SECURITY_INGEST_KEY** — Diganti dari default, sama di backend & collector
- [ ] **Docker** — Container restart policy `unless-stopped`
- [ ] **Backup** — Jadwalkan backup MySQL harian
- [ ] **Updates** — OS & dependency patch rutin

### Contoh Backup MySQL Harian

```bash
# Di Server 4 — buat cron backup
sudo mkdir -p /var/backups/mysql

# Tambah crontab
sudo crontab -e
```

Tambahkan baris:

```cron
0 2 * * * mysqldump -u uas_app -p'PASSWORD' uas_arkam | gzip > /var/backups/mysql/uas_arkam_$(date +\%Y\%m\%d).sql.gz
```

---

## 10. Rollback

### Rollback Backend (Server 2 & 3)

```bash
# Tag image sebelum update
docker tag uas-backend:latest uas-backend:previous

# Jika update gagal, rollback:
docker stop backend
docker rm backend
docker run -d \
  --name backend \
  --restart unless-stopped \
  --env-file .env \
  -p 127.0.0.1:8080:8080 \
  uas-backend:previous
```

### Rollback Frontend (Server 1)

```bash
# Simpan dist lama sebelum deploy baru
sudo cp -r /usr/share/nginx/html /usr/share/nginx/html.bak

# Rollback
sudo rm -rf /usr/share/nginx/html
sudo cp -r /usr/share/nginx/html.bak /usr/share/nginx/html
sudo systemctl reload nginx
```

### Rollback Nginx Config

```bash
sudo cp /etc/nginx/sites-available/infra-dashboard /etc/nginx/sites-available/infra-dashboard.bak
# Restore dari backup
sudo nginx -t && sudo systemctl reload nginx
```

---

## 11. Troubleshooting

### Frontend build gagal — Node.js 18 / `CustomEvent is not defined`

**Gejala:**
```
You are using Node.js 18.x. Vite requires Node.js version 20.19+ or 22.12+.
ReferenceError: CustomEvent is not defined
```

**Penyebab:** Node.js terlalu lama (Ubuntu default v18).

**Solusi A — Upgrade Node.js 20** (lihat [Section 6.1](#61-install-nodejs-20-untuk-build-frontend)):
```bash
sudo apt remove -y nodejs npm
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt install -y nodejs
node --version   # v20.19+

cd ~/UAS-ARKAM/frontend
rm -rf node_modules
npm ci
VITE_API_BASE_URL=/api npm run build
```

**Solusi B — Build via Docker** (tanpa upgrade Node di host):
```bash
cd ~/UAS-ARKAM/frontend
docker build --build-arg VITE_API_BASE_URL=/api -t uas-frontend-build .
docker create --name fe-tmp uas-frontend-build
docker cp fe-tmp:/usr/share/nginx/html ./dist
docker rm fe-tmp
sudo cp -r dist/* /usr/share/nginx/html/
```

### Backend tidak bisa connect ke MySQL

```bash
# Di Server 2 — test koneksi
mysql -h 10.0.0.4 -u uas_app -p -e "SELECT 1;"

# Cek firewall Server 4
sudo ufw status

# Cek MySQL bind address
sudo grep bind-address /etc/mysql/mysql.conf.d/mysqld.cnf

# Cek log backend
docker logs backend --tail 50
```

### Backend tidak bisa connect ke Redis

```bash
# Di Server 2
redis-cli -h 10.0.0.4 -a 'PASSWORD' ping

# Cek Redis bind & password
sudo grep -E "^bind|^requirepass" /etc/redis/redis.conf

# Restart Redis
sudo systemctl restart redis-server
```

### Nginx 502 Bad Gateway

```bash
# Pastikan Apache + backend running di Server 2 & 3
curl http://10.0.0.2/api/health
curl http://10.0.0.3/api/health

# Cek Apache di backend server
sudo systemctl status apache2
sudo tail -50 /var/log/apache2/uas-backend-error.log

# Cek container Go masih hidup
docker ps
curl http://127.0.0.1:8080/api/health   # di Server 2/3

# Cek nginx error log (Server 1)
sudo tail -50 /var/log/nginx/error.log

# Test nginx config
sudo nginx -t
```

### Apache 502 / 503 Bad Gateway (Server 2 & 3)

```bash
# Container backend mati atau port salah
docker ps -a
docker logs backend --tail 50
curl http://127.0.0.1:8080/api/health

# Modul proxy belum aktif
apache2ctl -M | grep proxy
sudo a2enmod proxy proxy_http proxy_wstunnel headers
sudo systemctl reload apache2

# Test config Apache
sudo apache2ctl configtest
sudo tail -50 /var/log/apache2/uas-backend-error.log
```

### WebSocket error 400 (dashboard / security)

**Gejala:** `wscat -c ws://IP/api/security/ws` → `Unexpected server response: 400`

**Penyebab:** Apache di Server 2/3 belum mem-proxy WebSocket untuk `/api/security/ws` (hanya `/api/dashboard/ws`).

**Perbaikan di Server 2 & 3:**

```bash
# Pastikan modul WebSocket aktif
sudo a2enmod proxy proxy_http proxy_wstunnel headers
sudo systemctl reload apache2

# Update Apache config — harus ada KEDUA baris WebSocket:
grep -E "dashboard/ws|security/ws" /etc/apache2/sites-available/uas-backend.conf

# Salin ulang dari repo jika perlu
sudo cp ~/UAS-ARKAM/deploy/backend/apache.conf /etc/apache2/sites-available/uas-backend.conf
sudo apache2ctl configtest && sudo systemctl reload apache2
```

Isi yang wajib ada di Apache:

```apache
ProxyPass        /api/dashboard/ws ws://127.0.0.1:8080/api/dashboard/ws
ProxyPassReverse /api/dashboard/ws ws://127.0.0.1:8080/api/dashboard/ws
ProxyPass        /api/security/ws ws://127.0.0.1:8080/api/security/ws
ProxyPassReverse /api/security/ws ws://127.0.0.1:8080/api/security/ws
```

**Perbaikan di Server 1 (Nginx):**

```bash
sudo cp ~/UAS-ARKAM/deploy/server1/nginx.conf /etc/nginx/sites-available/infra-dashboard
sudo nginx -t && sudo systemctl reload nginx
```

Pastikan location `/api/security/ws` ada dengan `modsecurity off` dan header Upgrade.

**Test end-to-end:**

```bash
# Langsung ke backend (di Server 2)
wscat -c ws://127.0.0.1:8080/api/security/ws

# Via Apache (di Server 2)
wscat -c ws://localhost/api/security/ws

# Via Nginx LB (dari Server 1 atau laptop)
wscat -c ws://192.168.56.7/api/security/ws
```

### WebSocket dashboard putus (Server 2 & 3)

```bash
# Pastikan modul proxy_wstunnel aktif
sudo a2enmod proxy_wstunnel
sudo systemctl reload apache2

# Cek baris WebSocket di config
grep -A2 "dashboard/ws" /etc/apache2/sites-available/uas-backend.conf

# Test dari Server 1 via LB
curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" \
  http://203.0.113.10/api/dashboard/ws
```

### Dashboard badge OFFLINE

```bash
# Cek health endpoint
curl http://localhost/api/health

# Cek apakah semua service hidup
sudo systemctl status nginx
docker ps && sudo systemctl status apache2   # di Server 2 & 3
sudo systemctl status mysql redis-server   # di Server 4
```

### Cache Hit Ratio selalu 0

```bash
# Pastikan Redis berjalan dan password benar
redis-cli -h 10.0.0.4 -a 'PASSWORD' ping

# Cek key cache di Redis
redis-cli -h 10.0.0.4 -a 'PASSWORD' KEYS 'cache:*'

# Hit endpoint GET 2x lalu cek dashboard
curl http://localhost/api/categories
curl http://localhost/api/categories
curl http://localhost/api/dashboard | jq '.stats'
```

### Current Server tidak berganti

```bash
# Pastikan SERVER_NAME berbeda di Server 2 vs Server 3
docker exec backend env | grep SERVER_NAME

# Pastikan Nginx upstream memuat kedua server
sudo nginx -T | grep server

# Test round-robin manual
for i in {1..10}; do curl -s http://localhost/api/server-info | jq -r .server_name; done
```

---

## 12. Panduan Pengujian Keamanan (Praktikum UAS)

> **Penting:** Jalankan semua serangan dari **mesin penyerang terpisah**, bukan dari Server 1 sendiri. Monitor hasil di `http://203.0.113.10/security`.

### 12.1 Persiapan Mesin Penyerang

```bash
# Di laptop / VM attacker (Kali Linux atau Ubuntu)
sudo apt install -y nikto nmap hydra gobuster dirb
```

### 12.2 a. Vulnerability Testing

```bash
# Scan vulnerability web
nikto -h http://203.0.113.10

# Scan port & script vuln
nmap -sV -sC --script vuln 203.0.113.10
```

**Hasil yang diharapkan:**
- Suricata IDS alert `PORT_SCAN` / `WEB_ATTACK` muncul di Security dashboard
- ModSecurity WAF may block suspicious HTTP payloads

### 12.3 b. SSH Bruteforce

```bash
# Buat wordlist kecil
echo -e "password\n123456\nadmin\nroot" > wordlist.txt

hydra -l deploy -P wordlist.txt ssh://203.0.113.10 -t 4 -V
```

**Hasil yang diharapkan:**
- Setelah 3 percobaan gagal → Fail2ban ban IP penyerang
- Event `SSH_BAN` muncul di Security dashboard (source: FAIL2BAN)

Verifikasi di Server 1:

```bash
sudo fail2ban-client status sshd
sudo iptables -L -n | grep REJECT
```

### 12.4 c. Directory Scan

```bash
gobuster dir -u http://203.0.113.10 -w /usr/share/wordlists/dirb/common.txt -t 20

# Alternatif
dirb http://203.0.113.10 /usr/share/wordlists/dirb/common.txt
```

**Hasil yang diharapkan:**
- ModSecurity WAF block request mencurigakan (403)
- Suricata alert `Directory brute force` atau IPS drop scanner UA
- Event `WAF`, `IDS`, atau `IPS` muncul realtime di web

### 12.5 Verifikasi Monitoring Web

1. Buka `http://203.0.113.10/security` di browser
2. Pastikan badge **Live** (WebSocket connected)
3. Jalankan serangan dari mesin penyerang
4. Amati:
   - Stat cards (WAF Blocks, SSH Bans, IDS Alerts, IPS Blocks) naik
   - Attack Timeline terisi event baru (< 10 detik)
   - Top Attacker IPs menampilkan IP penyerang
5. Screenshot untuk laporan UAS

### 12.6 Test Manual WAF (curl)

```bash
# SQL injection
curl -i "http://203.0.113.10/api/products?id=1 UNION SELECT 1,2,3--"

# XSS
curl -i -X POST http://203.0.113.10/api/categories \
  -H "Content-Type: application/json" \
  -d '{"name":"<script>alert(1)</script>","description":"test"}'
```

---

## Referensi File Project

| File | Lokasi | Fungsi |
|------|--------|--------|
| Nginx LB + WAF config | `deploy/server1/nginx.conf` | SPA + ModSecurity + LB + ingest ACL |
| ModSecurity | `deploy/server1/modsecurity/` | WAF rules & CRS setup |
| Fail2ban | `deploy/server1/fail2ban/` | SSH & WAF jails |
| Suricata | `deploy/server1/suricata/` | IDS/IPS rules |
| Security collector | `deploy/server1/security-collector/` | Log tailer → API ingest |
| Apache backend config | `deploy/backend/apache.conf` | Reverse proxy Apache → Docker Go :8080 (Server 2 & 3) |
| Backend env Server 2 | `deploy/server2/.env.example` | Template WEB_SERVER_1 |
| Backend env Server 3 | `deploy/server3/.env.example` | Template WEB_SERVER_2 |
| MySQL init | `deploy/server4/mysql-init.sql` | Buat DB & user |
| Redis config | `deploy/server4/redis.conf` | Template Redis production |
| SQL migration | `backend/migrations/001_init_schema.sql` | Schema + seed data |
| Backend Dockerfile | `backend/Dockerfile` | Build image backend |
| Frontend Dockerfile | `frontend/Dockerfile` | Build artifact frontend |
