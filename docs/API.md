# Infrastructure Monitoring Dashboard — API Documentation

Base URL (development): `http://localhost:8080/api`  
Base URL (production via Nginx): `/api`

**Production (4-server):** Request dari browser → Nginx LB (Server 1) → **Apache** (Server 2/3, port 80) → Go/Gin Docker (localhost:8080). Client tidak mengakses port 8080 secara langsung.

Semua response error menggunakan format:

```json
{ "error": "pesan error" }
```

---

## Health & Monitoring

### GET /health

Cek status backend, MySQL, dan Redis. **Tidak dicatat** di request log.

**Response 200:**

```json
{
  "backend": "ONLINE",
  "mysql": "ONLINE",
  "redis": "ONLINE"
}
```

### GET /server-info

Informasi server backend yang menangani request. Menggunakan Redis cache.

**Response 200:**

```json
{
  "server_name": "WEB_SERVER_1",
  "hostname": "backend-host-01"
}
```

### GET /dashboard/ws

**WebSocket** — stream statistik dashboard secara realtime. Setiap ada request API baru, server mem-broadcast payload dashboard terbaru ke semua client yang terhubung. Menggunakan Redis Pub/Sub agar sinkron antar instance backend (WEB_SERVER_1 & WEB_SERVER_2).

**URL (development):** `ws://localhost:8080/api/dashboard/ws`  
**URL (production via Nginx):** `ws(s)://<domain>/api/dashboard/ws`

**Pesan pertama setelah connect:** JSON payload identik dengan `GET /dashboard`.

**Update berikutnya:** JSON payload yang sama, dikirim otomatis saat statistik berubah (request log baru, CRUD, dll.).

**Catatan:** Endpoint ini tidak dicatat di request log dan tidak menggunakan Redis cache response.

---

**Response 200:**

```json
{
  "infrastructure": {
    "frontend": "ONLINE",
    "backend_1": "ONLINE",
    "backend_2": "ONLINE",
    "mysql": "ONLINE",
    "redis": "ONLINE",
    "load_balancer": "ONLINE"
  },
  "stats": {
    "total_categories": 3,
    "total_suppliers": 3,
    "total_products": 5,
    "total_transactions": 7,
    "total_requests": 120,
    "db_queries": 450
  },
  "current_server": {
    "server_name": "WEB_SERVER_1",
    "hostname": "backend-host-01"
  },
  "request_distribution": [
    { "server_name": "WEB_SERVER_1", "count": 65 },
    { "server_name": "WEB_SERVER_2", "count": 55 }
  ],
  "requests_per_hour": [
    { "hour": "2026-06-19 14:00", "count": 12 }
  ],
  "cache_analytics": [
    { "cache_status": "HIT", "count": 80 },
    { "cache_status": "MISS", "count": 30 },
    { "cache_status": "NONE", "count": 10 }
  ]
}
```

---

## Categories

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | /categories | List semua kategori (cached) |
| GET | /categories/:id | Detail kategori (cached) |
| POST | /categories | Buat kategori baru |
| PUT | /categories/:id | Update kategori |
| DELETE | /categories/:id | Hapus kategori |

**Request body (POST/PUT):**

```json
{
  "name": "Electronics",
  "description": "Optional description"
}
```

---

## Suppliers

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | /suppliers | List semua supplier (cached) |
| GET | /suppliers/:id | Detail supplier (cached) |
| POST | /suppliers | Buat supplier |
| PUT | /suppliers/:id | Update supplier |
| DELETE | /suppliers/:id | Hapus supplier |

**Request body (POST/PUT):**

```json
{
  "name": "TechSupply Co",
  "contact_email": "sales@example.com",
  "phone": "+62-21-5550101",
  "address": "Jakarta"
}
```

---

## Products

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | /products | List produk dengan relasi (cached) |
| GET | /products/:id | Detail produk (cached) |
| POST | /products | Buat produk |
| PUT | /products/:id | Update produk |
| DELETE | /products/:id | Hapus produk |

**Request body (POST/PUT):**

```json
{
  "name": "Managed Switch 24-Port",
  "sku": "SW-24P-001",
  "category_id": 1,
  "supplier_id": 1,
  "price": 4500000,
  "stock": 25
}
```

---

## Transactions

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | /transactions | List transaksi (cached) |
| GET | /transactions/:id | Detail transaksi (cached) |
| POST | /transactions | Buat transaksi IN/OUT |
| PUT | /transactions/:id | Update transaksi |
| DELETE | /transactions/:id | Hapus transaksi |

**Request body (POST/PUT):**

```json
{
  "product_id": 1,
  "qty": 5,
  "type": "OUT",
  "notes": "Customer order"
}
```

**Validasi OUT:** `stock >= qty` — jika tidak cukup, response **400**:

```json
{ "error": "insufficient stock for OUT transaction" }
```

Transaksi OUT mengurangi stok produk; IN menambah stok.

---

## Security Monitoring

### POST /security/ingest

Menerima event keamanan dari **security-collector** di Server 1. Memerlukan header `X-Ingest-Key`.

**Headers:**
```
X-Ingest-Key: <SECURITY_INGEST_KEY>
Content-Type: application/json
```

**Request body:**
```json
{
  "events": [
    {
      "source": "WAF",
      "event_type": "SQL_INJECTION",
      "severity": "HIGH",
      "source_ip": "10.0.0.50",
      "target": "/api/products",
      "message": "ModSecurity blocked SQLi attempt"
    }
  ]
}
```

**Response 201:** `{ "message": "1 events ingested" }`

**Catatan:** Endpoint ini tidak dicatat di `request_logs`. Di production, hanya accessible dari localhost via Nginx ACL.

### GET /security/overview

Statistik keamanan lengkap untuk halaman Security dashboard.

**Response 200:**
```json
{
  "components": {
    "waf": { "status": "ACTIVE", "count": 12 },
    "fail2ban": { "status": "ACTIVE", "count": 2, "extra": 5 },
    "suricata_ids": { "status": "ACTIVE", "count": 8 },
    "suricata_ips": { "status": "ACTIVE", "count": 1 }
  },
  "stats": {
    "total_events": 150,
    "waf_blocks": 45,
    "ssh_bans": 10,
    "ids_alerts": 30,
    "ips_blocks": 5
  },
  "events_per_hour": [{ "hour": "2026-06-19T10:00:00", "source": "WAF", "count": 3 }],
  "top_attack_ips": [{ "source_ip": "10.0.0.50", "count": 15 }],
  "recent_events": []
}
```

### GET /security/events

List event keamanan dengan pagination.

**Query params:** `source` (WAF|FAIL2BAN|IDS|IPS), `limit` (default 50), `offset`

### GET /security/ws

**WebSocket** — stream overview security secara realtime. Payload identik dengan `GET /security/overview`.

**URL (development):** `ws://localhost:8080/api/security/ws`  
**URL (production):** `ws(s)://<domain>/api/security/ws`

---

## Caching

- Semua endpoint GET (kecuali `/health`) menggunakan Redis cache dengan TTL `CACHE_TTL_SECONDS`.
- Cache key format: `cache:{resource}:{id|all}`
- Operasi CUD memicu invalidasi cache terkait.
- Setiap request GET mencatat `cache_status`: `HIT`, `MISS`, atau `NONE` (CUD) di `request_logs`.

## Environment Variables

| Variable | Default | Deskripsi |
|----------|---------|-----------|
| PORT | 8080 | Port HTTP server |
| SERVER_NAME | WEB_SERVER_1 | Nama server untuk logging |
| DB_HOST | localhost | Host MySQL |
| DB_PORT | 3306 | Port MySQL |
| DB_NAME | uas_arkam | Nama database |
| DB_USER | root | User MySQL |
| DB_PASSWORD | | Password MySQL |
| REDIS_HOST | localhost | Host Redis |
| REDIS_PORT | 6379 | Port Redis |
| REDIS_PASSWORD | | Password Redis |
| CACHE_TTL_SECONDS | 60 | TTL cache Redis |
| CORS_ORIGIN | http://localhost:5173 | Origin frontend |
| SECURITY_INGEST_KEY | dev-ingest-key-change-me | API key untuk security collector Server 1 |
