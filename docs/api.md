# HTTP API

Base URL lokal: `http://localhost:8080`. Request/response JSON. Handler membatasi ukuran body menjadi 1 MiB.

## 1. Create payment

`POST /payments`

Request:

```json
{
  "invoice_id": "invoice-001",
  "invoice_number": "INV-001",
  "amount": 125000,
  "currency": "IDR",
  "method": "QRIS",
  "idempotency_key": "invoice-001-qris-1",
  "callback_url": "https://merchant.example.test/payment/callback",
  "customer": {
    "name": "Demo User",
    "email": "demo@example.test",
    "phone": "08123456789"
  }
}
```

Field:
- `invoice_id` (required): ID invoice dari aplikasi pemanggil.
- `invoice_number` (optional): nomor invoice yang diteruskan ke provider contract.
- `amount` (required): integer positif dalam unit mata uang yang disepakati aplikasi.
- `currency` (optional): kode tiga huruf; default `PAYMENT_DEFAULT_CURRENCY`.
- `method` (required): `QRIS`, `VA`, `CC`, `KKI`, `BPD`, atau `EWALLET`.
- `idempotency_key` (required): key identifikasi request create.
- `customer` (optional): nama, email, telepon.
- `callback_url` (optional): URL callback yang diteruskan ke provider contract.
- `expires_at` (optional): timestamp expiry RFC3339.

Success: HTTP `201 Created`, berisi object `payment` dan `attempt`.

```json
{
  "payment": {
    "id": "PAYMENT_ID",
    "invoice_id": "invoice-001",
    "amount": 125000,
    "currency": "IDR",
    "method": "QRIS",
    "status": "PENDING",
    "created_at": "2026-12-28T10:00:00Z",
    "updated_at": "2026-12-28T10:00:00Z"
  },
  "attempt": {
    "id": "ATTEMPT_ID",
    "payment_id": "PAYMENT_ID",
    "attempt_number": 1,
    "provider": "xendit",
    "provider_reference": "xnd-ATTEMPT_ID",
    "idempotency_key": "invoice-001-qris-1",
    "method": "QRIS",
    "status": "PENDING",
    "payment_url": "https://mock-xendit.local/checkout/ATTEMPT_ID",
    "qr_code": "MOCKQR|xendit|xnd-ATTEMPT_ID|125000"
  }
}
```

Nilai ID dan timestamp hanya contoh. Jika provider call error setelah payment/attempt dibuat, handler dapat mengembalikan HTTP `202 Accepted` dengan result parsial. Periksa status attempt; jangan menganggap aman untuk mengulang tanpa memeriksa idempotency.

Contoh:

```bash
curl -i http://localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -d '{"invoice_id":"invoice-001","invoice_number":"INV-001","amount":125000,"currency":"IDR","method":"QRIS","idempotency_key":"invoice-001-qris-1","customer":{"name":"Demo User","email":"demo@example.test","phone":"08123456789"}}'
```

Error JSON: `{"error":"description of error"}`. Handler menggunakan HTTP `422` untuk error create/use case.

## 2. Get payment

`GET /payments/{id}`

```bash
curl -i http://localhost:8080/payments/PAYMENT_ID
```

Response berisi payment dan attempt terbaru yang tersedia. HTTP `404` jika payment tidak ditemukan.

## 3. Simulate webhook

`POST /webhooks/{provider}`

Path provider: `xendit`, `midtrans`, `doku`, atau `mock`.

Normalized mock event:

```json
{
  "event_id": "evt-xendit-001",
  "provider": "xendit",
  "provider_reference": "xnd-ATTEMPT_ID",
  "payment_id": "PAYMENT_ID",
  "status": "SUCCEEDED",
  "amount": 125000,
  "currency": "IDR"
}
```

Status terminal yang diterima adapter: `SUCCEEDED`, `FAILED`, `EXPIRED`, `CANCELLED`.

| Path | Header | Default value |
|---|---|---|
| `/webhooks/xendit` | `X-Xendit-Callback-Token` | `xendit-local-token` |
| `/webhooks/midtrans` | `X-Midtrans-Mock-Signature` | `midtrans-local-token` |
| `/webhooks/doku` | `X-DOKU-Mock-Signature` | `doku-local-token` |
| `/webhooks/mock` | `X-Mock-Token` | `local-mock-token` |

Example Xendit mock callback:

```bash
curl -i http://localhost:8080/webhooks/xendit \
  -H 'Content-Type: application/json' \
  -H 'X-Xendit-Callback-Token: xendit-local-token' \
  -d '{"event_id":"evt-xendit-001","provider":"xendit","provider_reference":"xnd-ATTEMPT_ID","payment_id":"PAYMENT_ID","status":"SUCCEEDED","amount":125000,"currency":"IDR"}'
```

Ganti ID dengan nilai dari response create. Untuk provider lain, sesuaikan path, header, token, provider name, dan prefix reference. Berhasil diproses menghasilkan HTTP `204 No Content`.

## Error behavior

- `400`: body webhook invalid atau error pemrosesan webhook.
- `404`: payment tidak ditemukan.
- `422`: kesalahan create/use case.
- `500`: error internal saat mengambil payment.

Ini perilaku handler saat ini, bukan kontrak final. Standarkan error code dan response envelope sebelum production.
