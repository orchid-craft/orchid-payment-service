# Payment lifecycle

## Create flow

```text
REQUEST
  |
  v
Validate invoice / amount / currency / method / idempotency
  |
  v
Find existing payment by invoice_id
  |-- found, same amount/currency/method --> return existing payment + latest attempt
  |-- found, different values -----------> conflict
  |
  v
Resolve one provider from payment method
  |
  v
Create Payment + Attempt(INITIATED)
  |
  v
Call Provider.CreatePayment
  |-- response --> save provider reference + instructions + status
  +-- uncertain error --> mark UNKNOWN; reconcile before retry
```

Catatan implementasi:
- `idempotency_key` wajib untuk request baru.
- Existing payment lookup berdasarkan `invoice_id`.
- Jika invoice sudah memiliki payment dengan amount/currency/method sama, use case mengembalikan payment lama. Pada jalur ini idempotency key request baru tidak dibandingkan dengan key attempt tersimpan.
- Endpoint retry/attempt berikutnya belum tersedia.
- Saat repository SQL dibuat, jangan menahan transaksi DB selama network call provider.

## Status overview

Payment:
- `PENDING`: menunggu hasil pembayaran.
- `SUCCEEDED`: pembayaran berhasil.
- `FAILED`: pembayaran gagal.
- `EXPIRED`: instruksi kedaluwarsa.
- `CANCELLED`: pembayaran dibatalkan.
- `REFUNDED`: refund; enum tersedia, use case belum ada.

Attempt:
- `INITIATED`: attempt dibuat, provider call belum selesai.
- `PENDING`: provider mengembalikan status menunggu.
- `UNKNOWN`: hasil provider call tidak dapat dipastikan.
- `SUCCEEDED`, `FAILED`, `EXPIRED`, `CANCELLED`: hasil terminal attempt.

## Webhook processing

Alur end-to-end khusus Xendit dijelaskan di [`xendit-end-to-end.md`](xendit-end-to-end.md).

```text
POST /webhooks/{provider}
       |
       v
Resolve adapter by provider name
       |
       v
Adapter verifies mock token + parses event
       |
       v
Find attempt by (provider, provider_reference)
       |
       v
Validate payment ID, amount, currency, status
       |
       v
Save event (dedupe provider + event_id)
       |
       v
Update attempt -> Update payment aggregate
```

Mock adapter hanya menerima status terminal `SUCCEEDED`, `FAILED`, `EXPIRED`, `CANCELLED`. Xendit mode HTTP memproses event resmi `payment_session.completed` / `payment_session.expired` dan memverifikasi header `x-callback-token`.

## Production transition rules

- `SUCCEEDED` harus terminal untuk payment; refund merupakan workflow terpisah.
- Callback duplicate harus idempotent.
- Callback out-of-order tidak boleh menurunkan status.
- Callback dengan provider/reference tidak cocok harus ditolak.
- Amount dan currency harus sama dengan payment internal.
- Event valid tetapi gagal dipersist harus dapat di-retry.
- Event yang belum dikenal jangan dianggap berhasil diproses.
- `UNKNOWN` diselesaikan melalui inquiry/reconciliation, bukan asumsi gagal.

## Retry and failover

Tidak ada automatic failover. Jika provider timeout, transaksi mungkin sudah tercipta di provider. Reconcile attempt lama terlebih dahulu. Attempt baru harus menjadi keputusan bisnis eksplisit dan tercatat sebagai attempt baru.
