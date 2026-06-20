# OpenTelemetry Demo Project — Employees CRUD (Northwind, Go, Docker)

Draft project untuk mendemonstrasikan instrumentasi **OpenTelemetry** pada aplikasi
Go yang melakukan operasi **CRUD** terhadap tabel `employees` pada database
**Northwind** (MySQL/MariaDB), lengkap sampai **deployment dengan Docker**, serta
catatan tentang **MCP server** (`.vscode/mcp.json`) yang dipakai untuk akses
database dari editor/agent.

## 1. Arsitektur

```
                ┌─────────────┐        OTLP/gRPC :4317        ┌──────────────────┐       OTLP/gRPC :4317      ┌──────────┐
curl / client → │ employees-  │ ─────────────────────────────▶│  otel-collector  │ ───────────────────────────▶│  jaeger  │
   (HTTP)       │ api (Go)    │                                │  (contrib)       │                              │ UI :16686│
                └─────┬───────┘                                └──────────────────┘                              └──────────┘
                      │ database/sql (go-sql-driver/mysql)
                      │ instrumented via otelsql
                      ▼
                ┌─────────────┐
                │   mysql /   │  (MariaDB 11, schema Northwind, tabel `employees`)
                │   mariadb   │
                └─────────────┘
```

- **employees-api**: REST API Go (`net/http` + `go-chi/chi`) untuk CRUD tabel `employees`.
- **Instrumentasi**:
  - `otelhttp` membungkus seluruh router → setiap request HTTP menghasilkan *server span*.
  - `otelsql` membungkus koneksi `database/sql` ke MySQL → setiap query menghasilkan *db client span* (child dari span HTTP) + metric `db.client.connections.*`.
  - Trace & metric dikirim via **OTLP gRPC** ke **OpenTelemetry Collector**.
- **otel-collector**: menerima OTLP, lalu meneruskan trace ke **Jaeger** dan metric ke `debug` exporter (log).
- **jaeger**: UI untuk melihat trace (`http://localhost:16686`).
- **mysql (mariadb)**: di-seed otomatis dari `database/database.sql` (dump Northwind penuh, termasuk tabel `employees`).

## 2. Struktur project

```
.
├── cmd/api/main.go                  # entrypoint
├── internal/
│   ├── config/                      # baca konfigurasi dari env var
│   ├── db/                          # koneksi MySQL + instrumentasi otelsql
│   ├── telemetry/                   # setup TracerProvider & MeterProvider (OTLP)
│   ├── employee/                    # model, repository (SQL), HTTP handler CRUD
│   └── httpserver/                  # router chi + middleware otelhttp
├── database/
│   ├── database.sql                 # dump Northwind asli
│   └── init/01-northwind.sql        # disalin ke sini, di-mount sebagai init script MySQL
├── deploy/otel-collector/config.yaml
├── postman/employees-api.postman_collection.json  # koleksi request CRUD
├── Dockerfile
├── docker-compose.yml
├── .vscode/mcp.json                 # konfigurasi MCP server (lihat bagian 10)
└── docs/opentelemetry.md            # dokumentasi lengkap (isi sama dengan README ini)
```

## 3. Instalasi prasyarat di WSL (Ubuntu)

Semua perintah di bawah dijalankan di dalam terminal **WSL** (distro Ubuntu/Debian).
Sesuaikan nama paket bila memakai distro lain.

### 3.1 Update sistem & tool dasar

```bash
sudo apt-get update && sudo apt-get upgrade -y
sudo apt-get install -y ca-certificates curl gnupg git build-essential
```

### 3.2 Install Go ≥ 1.26

Repo `apt` Ubuntu sering membawa versi Go yang lebih lama, jadi pasang langsung dari
tarball resmi:

```bash
GO_VERSION=1.26.3
curl -LO https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz
rm go${GO_VERSION}.linux-amd64.tar.gz

# tambahkan ke PATH (sekali saja)
echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
source ~/.bashrc

go version   # pastikan output: go version go1.26.3 linux/amd64
```

### 3.3 Install Docker Engine + Compose plugin (native di WSL2)

Bisa pakai **Docker Desktop** (aktifkan WSL Integration di Settings → Resources → WSL
Integration) **atau** install Docker Engine langsung di WSL seperti berikut:

```bash
# tambahkan repo resmi Docker
sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
sudo chmod a+r /etc/apt/keyrings/docker.gpg
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# jalankan tanpa sudo
sudo usermod -aG docker $USER
newgrp docker   # atau buka terminal WSL baru

# WSL2 default belum pakai systemd; start service docker manual bila perlu
sudo service docker start

docker --version
docker compose version
```

> Jika WSL2 sudah diaktifkan systemd-nya (`/etc/wsl.conf` → `[boot] systemd=true`),
> Docker bisa di-enable otomatis: `sudo systemctl enable --now docker`.

### 3.4 (Opsional) Install MySQL/MariaDB client — untuk cek data manual

Tidak wajib untuk menjalankan aplikasi (aplikasi Go connect langsung lewat driver),
tapi berguna untuk query manual / verifikasi data tanpa MCP server:

```bash
sudo apt-get install -y mariadb-client   # menyediakan binary `mysql`
mysql --version
```

Contoh konek ke MySQL yang dijalankan `docker compose` (port 3306 sudah di-publish ke host):

```bash
mysql -h 127.0.0.1 -P 3306 -u root -pnorthwind northwind -e "SELECT id, first_name, last_name, job_title FROM employees;"
```

### 3.5 (Opsional) Install Node.js & npm — diperlukan oleh MCP server

MCP server `mysql-store` di `.vscode/mcp.json` dijalankan lewat `npx`, jadi Node.js
harus tersedia di WSL (bukan di Windows host) bila editor menjalankan MCP lewat
remote-WSL:

```bash
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt-get install -y nodejs
node --version
npx --version
```

### 3.6 Cek semua versi sekaligus

```bash
go version && docker --version && docker compose version && mysql --version && node --version
```

### 3.7 Port yang dipakai

Pastikan port berikut bebas di WSL sebelum menjalankan stack:

| Port  | Dipakai oleh                |
|-------|------------------------------|
| 8080  | employees-api (HTTP)         |
| 3306  | MySQL/MariaDB                |
| 4317  | OTLP gRPC (otel-collector)   |
| 4318  | OTLP HTTP (otel-collector)   |
| 16686 | Jaeger UI                    |

```bash
sudo ss -tulpn | grep -E ':(8080|3306|4317|4318|16686)\b'   # harus kosong
```

## 4. Setup project

```bash
git clone <url-repo-anda> open-telemertry   # atau langsung masuk ke folder project ini
cd open-telemertry

# salin file env contoh, sesuaikan password DB bila perlu
cp .env.example .env

# download semua dependency Go (sesuai go.mod/go.sum yang sudah disertakan)
go mod download
go build ./...   # sanity check: harus sukses tanpa error
```

## 5. Menjalankan secara lokal (tanpa Docker, untuk development)

```bash
# 1. Jalankan dependency (mysql, otel-collector, jaeger) lewat compose
docker compose up -d mysql otel-collector jaeger

# 2. Jalankan API langsung dengan go run, arahkan ke service di atas
export DB_HOST=127.0.0.1 DB_USER=root DB_PASS=northwind DB_NAME=northwind
export OTEL_EXPORTER_OTLP_ENDPOINT=127.0.0.1:4317
go run ./cmd/api
```

## 6. Menjalankan full stack dengan Docker (deployment)

```bash
docker compose up -d --build
docker compose ps
```

Service yang naik:

| Service          | Image                                         | Port host        |
|------------------|------------------------------------------------|-------------------|
| employees-api    | build lokal (`Dockerfile`, multi-stage, distroless) | 8080         |
| mysql            | `mariadb:11.4`                                 | 3306              |
| otel-collector   | `otel/opentelemetry-collector-contrib:latest`  | 4317, 4318        |
| jaeger           | `jaegertracing/all-in-one:latest`              | 16686 (UI)        |

Cek aplikasi:

```bash
curl localhost:8080/healthz
```

Hentikan stack:

```bash
docker compose down        # tambahkan -v untuk hapus volume data MySQL
```

## 7. Endpoint CRUD `employees`

Field mengikuti tabel `employees` pada `database/database.sql`, minus kolom BLOB `attachments`.

| Method | Path               | Keterangan                |
|--------|--------------------|----------------------------|
| GET    | `/employees`       | List semua employee        |
| GET    | `/employees/{id}`  | Detail satu employee       |
| POST   | `/employees`       | Buat employee baru         |
| PUT    | `/employees/{id}`  | Update employee            |
| DELETE | `/employees/{id}`  | Hapus employee             |
| GET    | `/healthz`         | Health check                |

Contoh:

```bash
curl localhost:8080/employees

curl -X POST localhost:8080/employees \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Budi","last_name":"Santoso","email_address":"budi@example.com","job_title":"QA Engineer","city":"Jakarta","country_region":"Indonesia"}'

curl -X PUT localhost:8080/employees/10 \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Budi","last_name":"Santoso Updated","job_title":"Senior QA Engineer"}'

curl -X DELETE localhost:8080/employees/10
```

Setiap request di atas otomatis menghasilkan trace yang terlihat di Jaeger UI
(`http://localhost:16686` → service `employees-api`), berisi span HTTP (`GET /employees/{id}`, dst.)
dengan child span query SQL (`sql.stmt.query`, `sql.conn.exec`, dll).

### Postman / Insomnia collection

Koleksi request siap pakai ada di [`postman/employees-api.postman_collection.json`](postman/employees-api.postman_collection.json)
(mencakup semua endpoint di atas). Import ke Postman/Insomnia, lalu set variable
collection `base_url` (default `http://localhost:8080`) dan `employee_id` sesuai
data yang ingin diuji.

## 8. Konfigurasi (environment variables)

| Variable                       | Default            | Keterangan                                  |
|--------------------------------|---------------------|----------------------------------------------|
| `HTTP_PORT`                    | `8080`              | Port HTTP server                             |
| `DB_HOST` / `DB_PORT`          | `127.0.0.1` / `3306` | Host & port MySQL/MariaDB                   |
| `DB_USER` / `DB_PASS`          | `root` / (kosong)    | Kredensial DB                                |
| `DB_NAME`                      | `northwind`          | Nama database                                |
| `OTEL_SERVICE_NAME`            | `employees-api`      | Nama service di trace/metric                 |
| `OTEL_SERVICE_VERSION`         | `0.1.0`              | Versi service (atribut resource)             |
| `OTEL_EXPORTER_OTLP_ENDPOINT`  | `localhost:4317`     | Endpoint OTLP gRPC collector                 |

## 9. Akses database manual

Dua cara cek/ubah data Northwind langsung tanpa lewat API Go:

1. **`mysql` CLI** (lihat instalasi di 3.4):

   ```bash
   mysql -h 127.0.0.1 -P 3306 -u root -pnorthwind northwind

   MariaDB [northwind]> SHOW TABLES;
   MariaDB [northwind]> SELECT id, first_name, last_name, job_title FROM employees;
   MariaDB [northwind]> exit;
   ```

2. **MCP server** lewat editor/agent (lihat bagian 10).

## 10. MCP Server (`.vscode/mcp.json`)

File `.vscode/mcp.json` mendefinisikan **MCP (Model Context Protocol) server** bernama
`mysql-store` yang dijalankan via `npx @benborla29/mcp-server-mysql`. Server ini
memungkinkan AI agent/editor (mis. Claude Code, Copilot Chat yang mendukung MCP)
membaca dan menjalankan query langsung ke database MySQL Northwind:

```json
{
  "servers": {
    "mysql-store": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@benborla29/mcp-server-mysql"],
      "env": {
        "MYSQL_HOST": "192.168.1.7",
        "MYSQL_PORT": "3306",
        "MYSQL_USER": "root",
        "MYSQL_PASS": "",
        "MYSQL_DB": "northwind",
        "ALLOW_INSERT_OPERATION": "true",
        "ALLOW_UPDATE_OPERATION": "true",
        "ALLOW_DELETE_OPERATION": "true"
      }
    }
  }
}
```

Catatan penting:

- MCP server ini **terpisah** dari aplikasi `employees-api` — ia adalah tooling untuk
  membantu development/debugging lewat editor (agent bisa langsung `SELECT`/`INSERT`/`UPDATE`/`DELETE`
  ke northwind tanpa lewat API Go).
- Konfigurasi `MYSQL_HOST=192.168.1.7` mengarah ke instance MySQL **di luar** stack
  `docker-compose.yml` pada proyek ini (yang memakai service `mysql` di network compose).
  Jika ingin MCP server menyasar instance yang sama dengan `docker compose up`, ubah
  `MYSQL_HOST` ke `127.0.0.1` (port 3306 di-publish ke host) dan sesuaikan `MYSQL_PASS`
  dengan `DB_PASS` di `.env`.
- `ALLOW_INSERT/UPDATE/DELETE_OPERATION=true` berarti agent punya akses tulis penuh ke
  database — jangan arahkan ke database produksi.

## 11. Troubleshooting

- **App gagal connect DB saat compose up**: container `employees-api` menunggu
  `mysql` healthy (`db.WaitForReady` + `depends_on: condition: service_healthy`),
  biasanya tidak perlu retry manual. Cek `docker compose logs mysql`.
- **Trace tidak muncul di Jaeger**: pastikan `otel-collector` jalan (`docker compose logs otel-collector`)
  dan `OTEL_EXPORTER_OTLP_ENDPOINT` pada container `employees-api` mengarah ke `otel-collector:4317`
  (bukan `localhost`, karena beda container).
- **Build error `golang:1.26-alpine` tidak ditemukan**: pastikan tag image sesuai versi Go
  yang terpasang di WSL (`go version`); sesuaikan base image di `Dockerfile` bila berbeda.
- **`docker: command not found` / `Cannot connect to the Docker daemon`**: di WSL2 tanpa
  systemd, daemon Docker tidak auto-start; jalankan `sudo service docker start` di setiap
  sesi WSL baru, atau aktifkan `systemd=true` di `/etc/wsl.conf` lalu restart WSL
  (`wsl --shutdown` dari PowerShell).
- **`permission denied` saat `docker ...` tanpa sudo**: pastikan user sudah masuk grup
  `docker` (`sudo usermod -aG docker $USER`) dan sesi shell di-refresh (`newgrp docker`
  atau buka terminal baru).
- **Port sudah dipakai (`bind: address already in use`)**: cek proses yang memegang
  port dengan `sudo ss -tulpn | grep <port>`, lalu hentikan proses tersebut atau ubah
  mapping port di `docker-compose.yml`.
- **`mysql: command not found`**: install client di 3.4 (`sudo apt-get install -y mariadb-client`).
- **MCP server gagal start (`npx: command not found`)**: install Node.js sesuai 3.5;
  pastikan dijalankan di shell WSL yang sama dengan `PATH` Node.js, bukan di Windows host.
