# Project structure

Dokumen ini menjelaskan fungsi direktori, file penting, aturan ownership, dan lokasi yang tepat untuk menambahkan fitur. Struktur repository mengikuti layout **Orchid Starter**, dengan tambahan module payment dan adapter provider di `pkg/`.

## Repository tree

```text
.
├── cmd/
│   ├── api/main.go                 # HTTP API entrypoint (composition root via container)
│   ├── cli/                        # CLI entrypoint
│   ├── gql/main.go                 # GraphQL entrypoint
│   └── task/                       # Background task entrypoint
├── clients/                        # Starter inter-service HTTP clients
│   ├── base/
│   ├── external/
│   ├── internal/
│   └── client.go
├── config/
│   ├── config.go                   # Loader .env + env.Parse (Orchid Starter)
│   ├── model.go                    # LocalConfig (application, MySQL, Redis, ES, RabbitMQ, logger)
│   ├── payment.go                  # Tipe, validasi, dan loader env konfigurasi payment
│   ├── payment.example.yaml        # Contoh konfigurasi konseptual
│   └── payment_test.go
├── constants/
├── database/migrations/001_create_payments.sql
├── docker/
├── docs/
├── gql/                            # GraphQL schema dan generated code
├── infrastructure/
│   ├── elastic/
│   ├── memory/payment_store.go     # Implementasi PaymentStore in-memory
│   ├── mysql/
│   ├── rabbitmq/
│   └── redis/
├── internal/
│   ├── bootstrap/
│   │   ├── container/
│   │   │   ├── application_container.go  # DirectInjection + inisialisasi payment
│   │   │   ├── container.go              # Application container
│   │   │   └── payment.go                # Wiring provider, store, router, usecase payment
│   │   └── server/
│   │       └── restful_server/           # Chi server, route setup, handler HTTP
│   ├── common/
│   └── middleware/
├── modules/
│   ├── example/                    # Contoh module dari Orchid Starter
│   └── payment/
│       ├── delivery/api/rest/
│       │   ├── handler.go          # Registrasi route payment ke chi
│       │   └── v1/handler_v1.go    # Handler HTTP create/get/webhook
│       ├── domain/                 # Entity, enum, aturan domain
│       ├── port/provider.go        # Kontrak outbound Provider
│       ├── repository/contracts.go # Kontrak persistence PaymentStore
│       └── usecase/
│           ├── payment.go
│           ├── provider_router.go
│           └── *_test.go
├── observability/
├── pkg/
│   ├── doku/provider.go            # Adapter mock DOKU
│   ├── gomail/gomail.go            # Wrapper mail (Orchid Starter)
│   ├── midtrans/provider.go        # Adapter mock Midtrans
│   ├── mock/provider.go            # Adapter mock generik
│   ├── mockkit/                    # Mesin simulasi provider bersama + test kontrak
│   └── xendit/provider.go          # Adapter mock Xendit
├── scripts/
├── security/
├── .air.toml
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Tanggung jawab package

### `cmd/api`
Entrypoint HTTP API. `main.go` mengikuti pola Orchid Starter: membuat `container.NewContainer()`, memulai `restfulServer.NewServer(container)`, dan menyediakan graceful shutdown. Wiring payment tidak diletakkan di sini, melainkan di `internal/bootstrap/container` dan route setup di `internal/bootstrap/server/restful_server`. Jangan meletakkan business rule di sini.

### `modules/payment/domain`
Model dan aturan inti yang tidak bergantung pada HTTP, database, atau vendor.

| File | Tanggung jawab |
|---|---|
| `payment.go` | Entity payment yang terkait invoice |
| `payment_attempt.go` | Satu percobaan transaksi ke satu provider |
| `payment_event.go` | Event provider yang sudah dinormalisasi |
| `payment_method.go` | Daftar dan validasi payment method |
| `payment_status.go` | Status payment dan attempt |

### `modules/payment/port`
Kontrak outbound yang dibutuhkan use case. `provider.go` mendefinisikan interface `Provider`, request/response create dan inquiry, webhook request, serta customer. Interface dimiliki sisi pemakai, bukan adapter.

### `modules/payment/usecase`
Orkestrasi create/get/webhook, validasi command, pemilihan provider, penyimpanan payment/attempt, dan perubahan status. `provider_router.go` memetakan payment method ke satu provider dan menyediakan lookup provider berdasarkan nama untuk webhook historis.

### `modules/payment/repository`
Kontrak persistence (`PaymentStore`) dan error repository. Implementasi database tidak diletakkan di sini.

### `modules/payment/delivery/api/rest`
Adapter inbound HTTP yang mengikuti pola delivery Orchid Starter. `handler.go` (package `api`) mendaftarkan route pada router chi dan mengambil dependency dari container. `v1/handler_v1.go` (package `v1`) men-decode request, memanggil use case, dan menulis response. Tidak boleh memanggil provider atau repository secara langsung.

### `pkg/{xendit,midtrans,doku}`
Adapter outbound per payment gateway. Saat ini setiap `provider.go` mengkonfigurasi `pkg/mockkit.Provider` dengan nama provider, header/token mock, prefix reference, checkout base URL, dan tag VA. Pada integrasi nyata, package ini akan memiliki HTTP client, auth, DTO vendor, mapper status/error, dan verifikasi signature. Package pembungkus eksternal/payment gateway ditempatkan di `pkg/` agar selaras dengan struktur Orchid Starter.

### `pkg/mockkit`
Mesin simulasi bersama untuk membuat reference dan instruksi mock, inquiry, serta parse webhook normalized. Bukan integrasi vendor. `provider_test.go` menguji kontrak adapter Xendit, Midtrans, dan DOKU.

### `pkg/mock`
Adapter mock generik untuk test/fallback, bukan adapter PG tertentu.

### `infrastructure/memory`
Implementasi `repository.PaymentStore` di memory. Data hilang saat proses restart. Infrastructure lain (`mysql`, `redis`, `elastic`, `rabbitmq`) berasal dari Orchid Starter.

### `internal/bootstrap/container`
Wiring dependency aplikasi. `NewApplicationContainer` membuat koneksi infra (mock/real), clients, dan `PaymentDependencies` melalui `NewDefaultPaymentDependencies`. `payment.go` membangun provider map, router, store, dan use case payment dari environment.

### `internal/bootstrap/server/restful_server`
Server HTTP chi dan registrasi route. `payment_routes.go` mendaftarkan route payment melalui `SetupPaymentRoutes`.

### `config`
- `config.go` / `model.go`: konfigurasi aplikasi Orchid Starter (env + `.env`).
- `payment.go`: tipe, validasi, dan `LoadPaymentConfigFromEnv` untuk routing/default currency payment.
- `payment.example.yaml`: contoh konfigurasi konseptual, belum di-parse otomatis.

### `clients`
Client komunikasi antar-service bawaan Orchid Starter (external/internal). Bukan tempat adapter payment gateway.

### `database/migrations`
Draft schema MySQL untuk payments, attempts, dan webhook events. Belum ada repository SQL yang menggunakannya.

### `scripts`
Script bawaan Orchid Starter (`generate_gql.sh`, `generate_module.sh`).

## Ke mana perubahan diletakkan?

| Perubahan | Lokasi |
|---|---|
| Tambah status/method | `modules/payment/domain/` |
| Ubah kontrak provider | `modules/payment/port/provider.go` |
| Integrasi Xendit | `pkg/xendit/` |
| Integrasi Midtrans | `pkg/midtrans/` |
| Integrasi DOKU | `pkg/doku/` |
| Ubah routing | `modules/payment/usecase/provider_router.go` dan `config/payment.go` |
| Ubah alur bisnis | `modules/payment/usecase/payment.go` |
| Tambah endpoint | `modules/payment/delivery/api/rest/` |
| Ubah wiring payment | `internal/bootstrap/container/payment.go` |
| Daftarkan route | `internal/bootstrap/server/restful_server/payment_routes.go` |
| Tambah repository MySQL | `infrastructure/` dan wiring container |
| Ubah schema | `database/migrations/` |
| Tambah dokumentasi | `docs/` dan tautkan dari README |

## Dependency rules

1. `domain` tidak mengimpor adapter atau delivery.
2. `port` boleh menggunakan tipe domain, tetapi tidak mengimpor vendor adapter.
3. `usecase` bergantung pada interface repository/provider, bukan implementasi konkret.
4. `pkg/{xendit,midtrans,doku,mock}` mengimplementasikan interface `port.Provider`.
5. `delivery` memanggil use case, bukan repository/provider langsung.
6. `internal/bootstrap/container` dan route setup menghubungkan interface dengan implementasi konkret.
