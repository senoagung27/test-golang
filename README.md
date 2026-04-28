# Wallet REST API

API dompet digital dengan Go (Fiber), PostgreSQL, Redis, dan GORM. Transfer ke pengguna lain mendebit pengirim secara sinkron, lalu mengantre kredit penerima untuk diproses **worker** di background.

## Fitur

| Endpoint | Method | Auth |
|----------|--------|------|
| `/register` | POST | — |
| `/login` | POST | — |
| `/topup` | POST | Bearer JWT |
| `/pay` | POST | Bearer JWT |
| `/transfer` | POST | Bearer JWT |
| `/transactions` | GET | Bearer JWT |
| `/profile` | PUT | Bearer JWT |
| `/swagger` | GET | — (Swagger UI) |
| `/openapi.yaml` | GET | — (spesifikasi OpenAPI) |
| `/dashboard` | GET | — (monitor HTML, jika `MONITOR_DASHBOARD=true`) |
| `/monitor/queue` | GET | — (metrik antrean Redis + transfer `PENDING`) |

## Teknologi

- **Go** 1.22  
- **Fiber** v2  
- **PostgreSQL** 16  
- **Redis** 7 (antrean transfer)  
- **GORM** (AutoMigrate + file SQL di `migrations/`)

## Prasyarat

- [Docker](https://docs.docker.com/get-docker/) & Docker Compose (disarankan), atau  
- Go 1.22+, PostgreSQL, Redis di host untuk jalan lokal tanpa container API.

## Mulai cepat (Docker Compose)

Dari root repositori:

```bash
docker compose up -d --build
```

Layanan utama:

| Layanan | URL / port |
|---------|------------|
| API (via nginx) | http://localhost:8080 |
| PostgreSQL | `localhost:5432` (user/db: `api` / `wallet`, password `api`) |
| Redis | `localhost:6379` |
| pgAdmin | http://localhost:5050 — login `admin@local.dev` / `admin`; server DB sudah dikonfigurasi ke host `postgres` |

Pastikan **api** dan **worker** sama-sama berjalan agar transfer ke penerima selesai di background.

### Dokumentasi API

- Swagger UI: http://localhost:8080/swagger  
- OpenAPI mentah: http://localhost:8080/openapi.yaml  

### Variabel lingkungan

- Salin `.env.example` ke `.env` untuk menjalankan binary di **host** (`go run`). Isi default mengarah ke Postgres/Redis di `localhost`.  
- Di dalam Compose, environment diatur di `docker-compose.yml` (host DB untuk container: `postgres`, bukan `localhost`).

### Data contoh

1. **`example_data.sql` (Guntur / Budi, PIN `123456`)**  
   - **GORM + Docker** (skema dari AutoMigrate, lalu eksekusi SQL):
     ```bash
     docker compose up -d postgres
     docker compose --profile example run --rm load-example
     ```
   - **Lokal:** `go run ./cmd/loadexample -f example_data.sql` (pastikan `DATABASE_URL` di `.env`).  
   - **Langsung psql:**
     ```bash
     psql "postgres://api:api@localhost:5432/wallet?sslmode=disable" -f example_data.sql
     ```

2. **Seed Go (100 baris per tabel)** — mengosongkan tabel terkait lalu mengisi dummy:
   ```bash
   docker compose --profile seed run --rm seed
   ```
   Atau: `go run ./cmd/seed -wipe`. **PIN user seed:** `123456` (nomor `080000000000`–`080000000099`).

### Postman

Import file di folder `postman/`:

- `Wallet-API.postman_collection.json`  
- `Wallet-API.postman_environment.json` (`baseUrl`: http://localhost:8080)

## Jalan lokal (tanpa Docker untuk API)

1. Jalankan Postgres + Redis (boleh `docker compose up -d postgres redis` saja).  
2. `cp .env.example .env` dan sesuaikan.  
3. Binary:
   ```bash
   go run ./cmd/api
   go run ./cmd/worker   # terminal terpisah; wajib untuk kredit transfer
   ```

Default HTTP: `:8080` (tanpa nginx). Tanpa nginx, akses langsung `http://localhost:8080`.

## Uji

```bash
go test ./...
```

## Struktur proyek (ringkas)

```
cmd/api/         # server HTTP + embed OpenAPI / Swagger UI
cmd/worker/      # konsumen antrean transfer (Redis)
cmd/seed/        # dummy data (opsional)
cmd/loadexample/ # muat example_data.sql (AutoMigrate + SQL via GORM)
internal/        # config, database, handlers, middleware, models, queue, worker, …
migrations/     # SQL referensi
nginx/          # reverse proxy ke Compose `api`
pgadmin/        # servers.json + pgpass untuk pgAdmin
postman/        # koleksi & environment
example_data.sql
```

## Arsitektur transfer

1. **API** `POST /transfer`: validasi, debit pengirim, buat baris `Transfer` (`PENDING`), tulis ledger DEBIT pengirim, **push job** ke Redis (`TRANSFER_QUEUE_KEY`, default `transfer_jobs`).  
2. **Worker** `cmd/worker`: **blocking pop** dari Redis, kredit penerima, ledger CREDIT penerima, set transfer `COMPLETED`.

Tanpa worker atau Redis mati, debit pengirim bisa sudah terjadi tetapi penerima tidak menerima saldo.

## Produksi

- Ganti `JWT_SECRET` dan kredensial database.  
- Jangan commit `.env` (sudah di `.gitignore`).  
- Sesuaikan pgAdmin / password file jika diekspos ke jaringan.

## Lisensi

Sesuai kebijakan pemilik repositori / tugas pengumpulan.

---

## Kontribusi (branch & pull request)

1. Buat branch dari `main`: `git checkout main && git pull && git checkout -b feature/nama-fitur`
2. Commit perubahan, push: `git push -u origin feature/nama-fitur`
3. Buka **Pull Request** ke `main` di GitHub ([Compare & pull request](https://github.com/senoagung27/test-golang/compare)).

