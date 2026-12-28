# Data model and database schema

## Entity relationship

```text
Invoice (dimiliki aplikasi merchant)
    | 1
    v
  Payment
    | 1
    +------< PaymentAttempt
                 | 1
                 +------< PaymentWebhookEvent
```

Satu invoice memiliki satu payment pada model saat ini. Satu payment dapat memiliki beberapa attempt. Setiap attempt terikat pada satu provider dan provider reference. Satu attempt dapat menerima banyak webhook event.

## Domain objects

### Payment — `modules/payment/domain/payment.go`

| Field | Meaning |
|---|---|
| `ID` | Internal payment ID |
| `InvoiceID` | ID invoice aplikasi pemanggil |
| `Amount` | Nominal payment |
| `Currency` | Currency tiga huruf |
| `Method` | Payment method |
| `Status` | Status agregat payment |
| `PaidAt` | Waktu pembayaran berhasil |
| `CreatedAt`, `UpdatedAt` | Timestamp |

### PaymentAttempt — `modules/payment/domain/payment_attempt.go`

| Field | Meaning |
|---|---|
| `ID` | Internal attempt ID |
| `PaymentID` | Parent payment |
| `AttemptNumber` | Urutan attempt |
| `Provider` | Provider yang digunakan |
| `ProviderReference` | Reference dari provider |
| `IdempotencyKey` | Key request create |
| `Method` | Method attempt |
| `Status` | Status attempt |
| `PaymentURL` | URL instruksi/checkout |
| `QRCode` | Data QR mock |
| `AccountNumber` | VA number mock |
| `ExpiresAt`, `PaidAt` | Timestamp |

### PaymentEvent — `modules/payment/domain/payment_event.go`

Event callback yang sudah dinormalisasi. `EventID` digunakan untuk dedupe dalam scope provider. Event berisi provider reference, payment ID (jika tersedia), status, amount, currency, dan paid time.

## Status

Payment: `PENDING`, `SUCCEEDED`, `FAILED`, `EXPIRED`, `CANCELLED`, `REFUNDED` (refund enum tersedia, alur refund belum dibuat).

Attempt: `INITIATED`, `PENDING`, `UNKNOWN`, `SUCCEEDED`, `FAILED`, `EXPIRED`, `CANCELLED`.

Detail lifecycle ada di [`payment-lifecycle.md`](payment-lifecycle.md).

## MySQL migration

`database/migrations/001_create_payments.sql` membuat tiga tabel:

- `payments`: agregat payment, unique invoice ID.
- `payment_attempts`: provider reference, attempt number, idempotency key, instruksi pembayaran.
- `payment_webhook_events`: inbox event dan status processing, unique `(provider, event_id)`.

Migration ini draft dan belum digunakan oleh repository SQL.

## Schema alignment warning

Ada perbedaan tipe yang harus diselesaikan sebelum implementasi persistence:
- Domain memakai ID string, sedangkan migration menggunakan `BIGINT UNSIGNED` untuk primary key dan invoice ID.
- Domain attempt menggunakan string ID, sedangkan migration menggunakan numeric ID.
- Sesuaikan tipe `invoice_id` dengan schema invoice aplikasi pemanggil.
- Pastikan aturan unique invoice memang cocok dengan lifecycle bisnis.
- Definisikan retensi payload webhook dan masking/encryption data sensitif.

Jangan menganggap migration ini drop-in compatible dengan in-memory implementation. Putuskan ID strategy dan mapping repository terlebih dahulu.

## Production invariants

1. Payment dan initial attempt dibuat konsisten.
2. Idempotency key unik dan request fingerprint diverifikasi.
3. Provider reference unik dalam scope provider.
4. Webhook dedupe key unik.
5. Insert event dan update payment dilakukan atomik.
6. Callback terlambat tidak boleh mengubah `SUCCEEDED` menjadi gagal.
7. Provider name/reference historis disimpan pada attempt.
8. Gunakan atomic conditional update atau optimistic locking untuk callback concurrent.
