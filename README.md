# Orchid Payment Service

Payment service berbasis Go dengan pendekatan **Ports and Adapters (Hexagonal Architecture)** di atas struktur **Orchid Starter**. Repository ini menyediakan adapter mock terpisah untuk Xendit, Midtrans, DOKU, dan mock generik agar alur payment dapat dikembangkan dan diuji tanpa memanggil layanan eksternal.

> **Status: Xendit adapter siap integrasi nyata.** Jika `XENDIT_SECRET_KEY` diisi, `pkg/xendit` memanggil Xendit Payment Session API (`/sessions`); jika kosong, adapter memakai mock gateway lokal. `pkg/midtrans` dan `pkg/doku` masih memakai `pkg/mockkit`.

## Daftar isi

- [Kemampuan saat ini](#kemampuan-saat-ini)
- [Quick start](#quick-start)
- [Struktur repository](#struktur-repository)
- [Arsitektur singkat](#arsitektur-singkat)
- [Default routing](#default-routing)
- [HTTP API](#http-api)
- [Konfigurasi](#konfigurasi)
- [Dokumentasi lanjutan](#dokumentasi-lanjutan)
- [Testing](#testing)
- [Batasan dan pekerjaan sebelum production](#batasan-dan-pekerjaan-sebelum-production)

## Kemampuan saat ini

- Membuat payment berdasarkan `invoice_id`, amount, currency, dan payment method.
- Memilih tepat satu provider berdasarkan routing konfigurasi per payment method.
- Menyimpan satu `Payment` untuk satu invoice dan membuat `PaymentAttempt`.
- Mendukung beberapa attempt pada model data; endpoint retry/attempt baru belum tersedia.
- Menampilkan detail payment.
- Menerima webhook mock dan menormalkan status provider menjadi status internal.
- Melakukan deduplikasi webhook berdasarkan provider dan event ID pada in-memory store.
- Adapter mock terpisah untuk Xendit, Midtrans, DOKU, dan adapter generik `mock`.
- Bootstrap, dependency container, HTTP server (chi), config, observability, security, dan tooling mengikuti struktur Orchid Starter.

## Quick start

Persyaratan: Go 1.24.5 atau lebih baru.

```bash
git clone git@github.com:orchid-craft/orchid-payment-service.git
cd orchid-payment-service
cp .env.example .env
go test ./...
go run ./cmd/api
```

Server listen pada `0.0.0.0:8080` secara default. Untuk mengubah host/port, set `APP_HOST` dan `APP_PORT`.

> Untuk local run tanpa infrastruktur nyata, `.env.example` mengaktifkan `USE_MOCK_CONNECTION=true` sehingga container memakai koneksi mock MySQL, Elasticsearch, Redis, dan RabbitMQ. File `.env` dimuat otomatis oleh `config.GetLocalConfig()`.

## Struktur repository

```text
.
├── cmd/                             # Entrypoint: api, cli, gql, task (Orchid Starter)
│   └── api/main.go                  # HTTP API via container + restful server
├── clients/                         # Inter-service HTTP clients (Orchid Starter)
├── config/                          # Config aplikasi + config payment
│   ├── config.go
│   ├── model.go
│   ├── payment.go
│   ├── payment_test.go
│   └── payment.example.yaml
├── constants/
├── database/migrations/             # Draft schema MySQL
├── docker/
├── docs/                            # Dokumentasi teknis
├── gql/                             # GraphQL schema & generated code (Orchid Starter)
├── infrastructure/
│   ├── memory/payment_store.go      # Implementasi PaymentStore in-memory
│   ├── elastic/
│   ├── mysql/
│   ├── rabbitmq/
│   └── redis/
├── internal/
│   ├── bootstrap/
│   │   ├── container/               # Application container + wiring payment
│   │   └── server/restful_server/   # Chi server + route setup
│   ├── common/
│   └── middleware/
├── modules/
│   ├── example/                     # Contoh module Orchid Starter
│   └── payment/
│       ├── delivery/api/rest/       # HTTP handlers + route registration
│       ├── domain/                  # Entity, enum, aturan domain
│       ├── port/                    # Contract Provider
│       ├── repository/              # Contract persistence
│       └── usecase/                 # Orkestrasi payment dan provider router
├── observability/
├── pkg/
│   ├── doku/provider.go             # Adapter mock DOKU
│   ├── gomail/                      # Mail wrapper (Orchid Starter)
│   ├── midtrans/provider.go         # Adapter mock Midtrans
│   ├── mock/provider.go             # Adapter mock generik
│   ├── mockkit/                     # Mekanisme simulasi bersama
│   └── xendit/                      # Adapter Xendit (HTTP gateway + mock fallback)
│       ├── client.go
│       ├── dto.go
│       ├── mock.go
│       └── provider.go
├── scripts/
├── security/
├── .air.toml
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

Lihat [`docs/project-structure.md`](docs/project-structure.md) untuk rincian setiap direktori dan file.

## Arsitektur singkat

```text
HTTP Client -> modules/payment/delivery/api/rest
                    |
                    v
             PaymentUsecase
               |          |
               |          +-> ProviderRouter -> port.Provider
               |                               |-> pkg/xendit
               |                               |-> pkg/midtrans
               |                               +-> pkg/doku
               +-> PaymentStore -> infrastructure/memory
```

`modules/payment` tidak mengimpor package provider konkret. Kontrak provider didefinisikan di `modules/payment/port`; implementasinya berada di `pkg/*`. Wiring konkret dilakukan di `internal/bootstrap/container` dan route didaftarkan di `internal/bootstrap/server/restful_server`.

## Default routing

| Payment method | Provider mock |
|---|---|
| `QRIS` | `xendit` |
| `VA` | `midtrans` |
| `CC` | `doku` |
| `KKI` | `xendit` |
| `BPD` | `midtrans` |
| `EWALLET` | `xendit` |

Routing dapat diubah per method dengan environment variable `PAYMENT_ROUTE_<METHOD>`. Tidak ada automatic failover.

## HTTP API

| Method | Path | Kegunaan |
|---|---|---|
| POST | `/payments` | Membuat payment |
| GET | `/payments/{id}` | Mengambil payment dan attempt terbaru |
| POST | `/webhooks/{provider}` | Menerima webhook mock provider |
| GET | `/health-check` | Health check (Orchid Starter) |

Detail request, response, contoh curl, dan webhook ada di [`docs/api.md`](docs/api.md).

## Konfigurasi

Lihat [`.env.example`](.env.example) dan [`config/payment.example.yaml`](config/payment.example.yaml). Penjelasan variabel dan perilaku default ada di [`docs/configuration.md`](docs/configuration.md).

## Dokumentasi lanjutan

- [Peta struktur project](docs/project-structure.md)
- [Arsitektur dan dependency direction](docs/architecture.md)
- [Lifecycle payment dan status](docs/payment-lifecycle.md)
- [Alur end-to-end payment dengan Xendit](docs/xendit-end-to-end.md)
- [Provider adapter dan mock behavior](docs/providers.md)
- [HTTP API dan contoh request](docs/api.md)
- [Konfigurasi](docs/configuration.md)
- [Data model dan database schema](docs/data-model.md)
- [Development dan testing](docs/development.md)
- [Batasan dan production readiness](docs/limitations.md)

## Testing

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## Batasan dan pekerjaan sebelum production

Implementasi ini belum production-ready. Persistence masih in-memory, validasi webhook Xendit memakai header `x-callback-token` resmi sedangkan provider lain masih token mock, belum ada retry/reconciliation worker, belum ada authentication/authorization API, dan skema SQL belum dihubungkan ke repository MySQL. Daftar rinci dan rekomendasi urutan pengerjaan ada di [`docs/limitations.md`](docs/limitations.md).
