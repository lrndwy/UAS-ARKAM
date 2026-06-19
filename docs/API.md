# Infrastructure Monitoring Dashboard — API Documentation

Base URL (development): `http://localhost:8080/api`  
Base URL (production via Nginx): `/api`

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

### GET /dashboard

Statistik lengkap infrastruktur dan aplikasi. Menggunakan Redis cache.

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
