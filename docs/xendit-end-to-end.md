# Alur end-to-end payment dengan Xendit

Dokumen ini menjelaskan topologi, urutan pendaftaran provider, dan alur request dari `POST /payments` sampai status payment final menggunakan adapter Xendit.

## 1. Topologi layer

```text
Client
  │
  │ HTTP JSON
  ▼
Chi Router (internal/bootstrap/server/restful_server)
  │
  ▼
Handler HTTP v1 (modules/payment/delivery/api/rest/v1)
  │
  ▼
PaymentUsecase (modules/payment/usecase/payment.go)
  │
  ├──► PaymentStore (infrastructure/memory/payment_store.go)
  │
  └──► ProviderRouter (modules/payment/usecase/provider_router.go)
            │
            ├── xendit.Provider (pkg/xendit)
            │       ├── mockGateway  → jika XENDIT_SECRET_KEY kosong
            │       └── httpGateway  → jika XENDIT_SECRET_KEY diisi
            │               └── POST/GET https://api.xendit.co/sessions
            │
            ├── midtrans.Provider
            ├── doku.Provider
            └── mock.Provider
```

Kontrak utama:

- `modules/payment/port/provider.go` — interface `Provider` yang dipakai semua PG.
- `modules/payment/usecase/provider_router.go` — memilih provider berdasarkan `PaymentMethod`.
- `pkg/xendit/provider.go` — adapter `port.Provider` untuk Xendit.
- `pkg/xendit/client.go` — HTTP client nyata ke Xendit Payment Session API.
- `pkg/xendit/mock.go` — gateway mock lokal.

## 2. Kapan provider didaftarkan

Semua provider didaftarkan saat startup aplikasi, sebelum server melayani request:

```text
main()
  └─ container.NewContainer()
       └─ NewApplicationContainer()
            └─ NewDefaultPaymentDependencies()
                 ├─ config.LoadPaymentConfigFromEnv()
                 │    ├─ baca PAYMENT_DEFAULT_CURRENCY
                 │    ├─ baca PAYMENT_ROUTE_<METHOD>
                 │    └─ tentukan routing default
                 │
                 ├─ bangun map providers:
                 │    ├─ xendit.New(Config{...})
                 │    ├─ midtrans.New(...)
                 │    ├─ doku.New(...)
                 │    └─ mock.Provider{...}
                 │
                 ├─ NewPaymentDependencies(cfg, providers)
                 │    ├─ cfg.Validate()
                 │    ├─ NewProviderRouter(providers, cfg.Routing)
                 │    └─ NewPaymentUsecase(store, router, currency)
                 │
                 └─ memory.NewPaymentStore()
```

Di dalam `xendit.New(...)`:

- Jika `XENDIT_SECRET_KEY` kosong → `mockGateway`.
- Jika `XENDIT_SECRET_KEY` diisi → `httpGateway` dengan Basic Auth `secret_key:`.

`NewProviderRouter` melakukan dua validasi saat startup:

1. Semua provider yang didaftarkan harus punya nama valid.
2. Semua method di `cfg.Routing` harus menunjuk provider yang terdaftar.

Jadi Xendit terdaftar di router pada saat startup, bukan saat request pertama masuk. Jika routing mengarah ke provider yang tidak ada, aplikasi gagal start.

Setelah container siap, `restfulServer.NewServer(container)` mendaftarkan route:

- `POST /payments`
- `GET /payments/{id}`
- `POST /webhooks/{provider}`

## 3. Kapan Xendit digunakan

Xendit baru dipilih saat request `POST /payments` masuk, berdasarkan nilai `method` dan konfigurasi:

```env
PAYMENT_ROUTE_QRIS=xendit
PAYMENT_ROUTE_VA=midtrans
PAYMENT_ROUTE_CC=doku
PAYMENT_ROUTE_KKI=xendit
PAYMENT_ROUTE_BPD=midtrans
PAYMENT_ROUTE_EWALLET=xendit
```

Dengan default saat ini, Xendit digunakan untuk:

- `QRIS`
- `KKI`
- `EWALLET`

Jika salah satu env diubah, misalnya `PAYMENT_ROUTE_EWALLET=midtrans`, maka Xendit tidak dipakai untuk e-wallet.

Selain saat create payment, Xendit juga dipakai saat webhook masuk ke `/webhooks/xendit`.

## 4. Alur create payment

```text
POST /payments
  │
  ▼
PaymentHandler.Create
  │
  ▼
PaymentUsecase.Create
  │
  ├─ validasi invoice_id, amount, method, currency, idempotency_key
  ├─ cek idempotency berdasarkan invoice_id
  │    ├─ jika invoice sudah ada + amount/currency/method sama
  │    │    → kembalikan payment + attempt terakhir
  │    └─ jika berbeda → ErrIdempotencyConflict
  │
  ├─ router.Resolve(method)
  │    └─ contoh method=QRIS → provider=xendit
  │
  ├─ buat Payment (status PENDING)
  ├─ buat PaymentAttempt (status INITIATED, provider=xendit)
  ├─ simpan payment + attempt ke store
  │
  ├─ provider.CreatePayment(request)
  │    │
  │    ▼
  │  xendit.Provider.CreatePayment
  │    │
  │    ▼
  │  httpGateway.CreatePayment
  │    ├─ mapping method → channel Xendit
  │    ├─ bangun payload Payment Session
  │    └─ POST https://api.xendit.co/sessions
  │         Authorization: Basic base64(secret_key:)
  │         body:
  │         {
  │           "session_type": "PAY",
  │           "mode": "PAYMENT_LINK",
  │           "reference_id": "<attempt_id>",
  │           "amount": ...,
  │           "currency": "IDR",
  │           "country": "ID",
  │           "allowed_payment_channels": [...],
  │           "customer": {...},
  │           "expires_at": "...",
  │           "metadata": {...}
  │         }
  │
  │    ◄── response Xendit:
  │         payment_session_id
  │         status
  │         payment_link_url
  │         expires_at
  │
  ├─ update attempt:
  │    provider_reference = payment_session_id
  │    status = PENDING
  │    payment_url = payment_link_url
  │    expires_at = ...
  │
  └─ HTTP 201:
       {
         "payment": {...status: PENDING...},
         "attempt": {...provider: "xendit"...}
       }
```

Jika panggilan ke Xendit gagal:

- attempt diubah menjadi `UNKNOWN`;
- handler mengembalikan `202 Accepted` dengan data payment/attempt;
- hasil di provider belum pasti dan perlu rekonsiliasi sebelum retry.

Jika `expires_at` tidak dikirim client, use case memberi default expiry 30 menit dari waktu pembuatan.

## 5. Proses pembayaran di sisi customer

Response create payment mengembalikan `attempt.payment_url` dari Xendit.

```text
Client menerima payment_url
  │
  ▼
Customer membuka hosted payment page Xendit
  │
  ▼
Customer membayar sesuai channel:
  - QRIS scan QR
  - e-wallet OVO/DANA/GOPAY/SHOPEEPAY/LINKAJA
  - kartu untuk CC/KKI
  - virtual account jika Xendit dipakai untuk VA
  │
  ▼
Xendit memproses pembayaran
  │
  ▼
Xendit mengirim webhook ke:
POST https://<domain-service>/webhooks/xendit
```

Webhook Xendit harus didaftarkan di dashboard Xendit, dan token callback di dashboard harus sama dengan:

```env
XENDIT_CALLBACK_TOKEN=...
```

Header yang diverifikasi:

```text
x-callback-token: <token>
```

Catatan: `callback_url` pada request create payment diteruskan sebagai `success_return_url` dan `cancel_return_url` untuk halaman checkout, bukan URL webhook.

## 6. Alur webhook sampai status final

```text
POST /webhooks/xendit
  │
  ▼
PaymentHandler.Webhook
  │
  ▼
PaymentUsecase.HandleWebhook
  │
  ├─ router.ResolveProvider("xendit")
  │
  ├─ xendit.Provider.ParseWebhook
  │    ├─ verifikasi header x-callback-token
  │    ├─ decode payload event Xendit
  │    ├─ mapping status Xendit → AttemptStatus
  │    ├─ jika amount/currency tidak ada di payload:
  │    │    → GET /sessions/{payment_session_id}
  │    └─ hasilkan domain.PaymentEvent
  │
  ├─ cari attempt berdasarkan:
  │    (event.Provider, event.ProviderReference)
  │    ProviderReference = payment_session_id
  │
  ├─ validasi amount, currency, payment ID
  │
  ├─ SaveWebhookEvent(event)
  │    └─ deduplikasi event berdasarkan provider + event_id
  │
  ├─ update attempt:
  │    status = event.Status
  │    paid_at = event.PaidAt
  │
  ├─ update payment:
  │    SUCCEEDED → PaymentStatusSucceeded
  │    FAILED    → PaymentStatusFailed
  │    EXPIRED   → PaymentStatusExpired
  │    CANCELLED → PaymentStatusCancelled
  │
  └─ HTTP 204 No Content
```

Event Xendit yang didukung:

- `payment_session.completed` → `SUCCEEDED`
- `payment_session.expired` → `EXPIRED`
- status `CANCELED`/`CANCELLED` → `CANCELLED`

## 7. Client mengecek status akhir

```text
GET /payments/{id}
  │
  ▼
PaymentHandler.Get
  │
  ▼
PaymentUsecase.Get
  │
  ▼
PaymentStore.GetPaymentByID
  │
  └─ ambil attempt terakhir dari store
       │
       └─ HTTP 200 { payment, attempt }
```

Status payment berubah dari `PENDING` menjadi `SUCCEEDED`/`FAILED`/`EXPIRED`/`CANCELLED` setelah webhook berhasil diproses.

## 8. Mapping method ke channel Xendit

Saat `httpGateway` membuat session, channel yang dikirim:

| Method | Channel Xendit |
|---|---|
| `QRIS` | `QRIS` |
| `VA` | daftar VA bank: BCA, BNI, BRI, Mandiri, Permata, CIMB, BSI, BJB, BNC, BSS, Muamalat, HANA |
| `CC` | `CARDS` |
| `KKI` | `CARDS` |
| `EWALLET` | `XENDIT_EWALLET_CHANNEL`, default `OVO,DANA,GOPAY,SHOPEEPAY,LINKAJA` |
| `BPD` | fallback ke daftar VA karena Xendit tidak punya channel BPD generik |

## 9. Ringkasan kapan didaftarkan vs digunakan

| Tahap | Kejadian |
|---|---|
| Startup | `xendit.New()` dibuat dan dimasukkan ke map `providers` |
| Startup | `ProviderRouter` memvalidasi semua route method → provider |
| Startup | Route HTTP didaftarkan, termasuk `/webhooks/{provider}` |
| Request `POST /payments` | `router.Resolve(method)` memilih Xendit jika method di-route ke Xendit |
| Create payment | Xendit `POST /sessions` dipanggil untuk membuat payment link |
| Webhook masuk | `router.ResolveProvider("xendit")` memilih adapter Xendit |
| Webhook valid | Status attempt + payment diperbarui |
| `GET /payments/{id}` | Client melihat status final dari store |

## 10. Catatan kondisi saat ini

- Store payment masih in-memory (`infrastructure/memory/payment_store.go`), jadi data hilang saat restart dan belum production-ready.
- `GET /payments/{id}` saat ini hanya membaca store, belum melakukan inquiry ulang ke Xendit lewat `provider.GetPayment`.
- Xendit `GetPayment` baru dipakai saat parsing webhook jika payload tidak menyertakan amount/currency.
- Untuk production, webhook URL harus berupa URL publik yang bisa dijangkau Xendit, dan `XENDIT_CALLBACK_TOKEN` harus sama dengan token di dashboard Xendit.
- `XENDIT_SECRET_KEY` kosong berarti mode mock; isi secret key untuk memakai API Xendit sungguhan.
- Mode mock memakai reference `xnd-<ATTEMPT_ID>` dan URL checkout mock; mode HTTP memakai `payment_session_id` dan `payment_link_url` dari Xendit.
- Channel BPD belum punya padanan langsung di Xendit sehingga fallback ke channel VA.
