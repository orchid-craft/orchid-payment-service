# Provider adapters

## Provider registry

| Provider | Package | Header webhook mock | Reference prefix |
|---|---|---|---|
| `xendit` | `pkg/xendit` | `X-Xendit-Callback-Token` | `xnd-` |
| `midtrans` | `pkg/midtrans` | `X-Midtrans-Mock-Signature` | `mdt-` |
| `doku` | `pkg/doku` | `X-DOKU-Mock-Signature` | `dku-` |
| `mock` | `pkg/mock` | `X-Mock-Token` | `mock-` |

Header dan prefix reference pada tabel tersebut adalah konvensi mode mock. Pada mode HTTP Xendit, `provider_reference` adalah `payment_session_id`, `payment_url` adalah `payment_link_url`, dan header webhook yang diverifikasi adalah `x-callback-token` (fallback `X-Xendit-Callback-Token` untuk mock).

## Shared contract

Semua adapter mengimplementasikan `modules/payment/port.Provider`:

```go
type Provider interface {
    CreatePayment(context.Context, CreatePaymentRequest) (*CreatePaymentResponse, error)
    GetPayment(context.Context, GetPaymentRequest) (*GetPaymentResponse, error)
    ParseWebhook(context.Context, WebhookRequest) (*domain.PaymentEvent, error)
}
```

### CreatePayment

Input provider-neutral berisi payment ID, attempt ID, invoice number, amount, currency, method, customer, expiry, callback URL, dan idempotency key. Output berisi provider reference, status, payment URL, QR code, account number, dan expiry.

### GetPayment

Menerima provider reference dan mengembalikan status normalized. Pada mock saat ini hasil inquiry selalu `PENDING` jika reference memiliki prefix adapter tersebut.

### ParseWebhook

Harus memverifikasi callback sebelum mengembalikan event. Mock hanya membandingkan header token lokal, memvalidasi provider/reference, dan decode JSON normalized.

## Mock behavior

| Method | Simulasi |
|---|---|
| `QRIS` | Payment URL mock + string `MOCKQR` |
| `VA` | Account number deterministik untuk attempt + payment URL |
| `BPD` | Diperlakukan seperti VA |
| `CC` | Payment URL mock untuk alur kartu |
| `KKI` | Payment URL mock untuk alur kartu |
| `EWALLET` | Payment URL mock untuk alur e-wallet |

Create menghasilkan status awal `PENDING`. Tidak ada transaksi eksternal. Inquiry tidak mengubah status; status terminal disimulasikan dengan webhook.

## Add a provider adapter

1. Buat `pkg/<provider>`.
2. Buat tipe `Provider` yang mengimplementasikan `port.Provider`.
3. Tambahkan compile-time assertion: `var _ port.Provider = Provider{}`.
4. Daftarkan instance di composition root.
5. Tambahkan `ProviderName` dan route config jika provider harus dipilih oleh router.
6. Tambahkan test create/inquiry/webhook, invalid token/signature, malformed payload, mismatch, dan status mapping.
7. Dokumentasikan konfigurasi dan callback endpoint.

DTO vendor jangan diletakkan di domain atau port. Simpan di package adapter.

## Xendit adapter

`pkg/xendit` memiliki dua mode:

- **Mock gateway** (`mock.go`): dipakai saat `XENDIT_SECRET_KEY` kosong untuk local development/test.
- **HTTP gateway** (`client.go`): dipakai saat `XENDIT_SECRET_KEY` diisi; memanggil Xendit Payment Session API `POST /sessions` dan `GET /sessions/{id}` dengan Basic Auth (`secret_key:`).

Mapping method ke `allowed_payment_channels`:

| Method | Channel Xendit |
|---|---|
| `QRIS` | `QRIS` |
| `VA` | `BCA_VIRTUAL_ACCOUNT`, `BNI_VIRTUAL_ACCOUNT`, `BRI_VIRTUAL_ACCOUNT`, `MANDIRI_VIRTUAL_ACCOUNT`, `PERMATA_VIRTUAL_ACCOUNT`, dll |
| `CC`, `KKI` | `CARDS` |
| `EWALLET` | dari `XENDIT_EWALLET_CHANNEL` (default `OVO,DANA,GOPAY,SHOPEEPAY,LINKAJA`) |
| `BPD` | fallback ke channel VA (Xendit tidak punya channel BPD generik) |

`CreatePayment` membuat Payment Session mode `PAYMENT_LINK` dan mengembalikan `payment_session_id` sebagai provider reference serta `payment_link_url` sebagai payment URL. `GetPayment` membaca `GET /sessions/{id}`. Webhook memverifikasi header `x-callback-token` dan memproses event `payment_session.completed` / `payment_session.expired`.

Detail topologi, urutan registrasi, dan alur end-to-end ada di [`xendit-end-to-end.md`](xendit-end-to-end.md).

## Replace mock with real integration

Di setiap package provider implementasikan HTTP client dengan timeout, authentication, DTO resmi, mapping error/status, idempotency, signature verification, inquiry/reconciliation, dan sanitasi log. Jangan mengasumsikan semua PG memiliki semantik QRIS/VA/kartu, expiry, refund, callback, dan idempotency yang sama. Ikuti dokumentasi resmi versi API yang dipakai.
