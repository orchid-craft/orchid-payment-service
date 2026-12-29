# Architecture

## Style

Service menggunakan **Ports and Adapters (Hexagonal Architecture)**. Tujuannya menjaga aturan payment tetap independen dari HTTP, database, dan API vendor.

## Component diagram

```text
HTTP Client
    |
    v
modules/payment/delivery/api/rest
    |
    v
modules/payment/usecase/PaymentUsecase
    |                         |
    |                         +--> PaymentStore interface
    |                                  |
    |                                  v
    |                           infrastructure/memory
    |
    +--> ProviderRouter
             |
             v
        port.Provider
          |       |       |
          v       v       v
       xendit  midtrans  doku
          \       |      /
           +--- mockkit --+
```

## Dependency direction

```text
delivery ---> usecase ---> domain
                  |  \
                  |   +----> port.Provider
                  +--------> repository.PaymentStore

pkg/<provider> ---> port.Provider + domain
infrastructure/<implementation> ---> repository.PaymentStore + domain
cmd/api ---> concrete adapters + usecase + delivery + infrastructure
```

Use case tidak boleh mengimpor `pkg/xendit`, `midtrans`, atau `doku`.

## Create flow

1. Client mengirim `POST /payments`.
2. Handler decode JSON menjadi `CreatePaymentCommand`.
3. Use case memvalidasi invoice ID, amount, method, currency, dan idempotency key.
4. Use case mencari payment berdasarkan invoice ID. Jika ada dengan amount/currency/method sama, hasil lama dikembalikan; jika berbeda, conflict.
5. Router memilih satu provider berdasarkan payment method.
6. Use case membuat payment dan attempt.
7. Use case memanggil `Provider.CreatePayment`.
8. Adapter mengembalikan provider reference dan instruksi pembayaran (Xendit mode HTTP: `payment_session_id` dan `payment_link_url`; mode mock: reference/URL lokal).
9. Use case menyimpan hasil dan mengembalikan payment + attempt.

Detail alur Xendit ada di [`xendit-end-to-end.md`](xendit-end-to-end.md).

## Webhook flow

1. Provider memanggil `POST /webhooks/{provider}`.
2. Handler membaca header/body dan provider dari path.
3. Use case mencari adapter berdasarkan nama provider, bukan route method saat ini.
4. Adapter memverifikasi token mock, decode event, dan menghasilkan `domain.PaymentEvent`.
5. Use case mencari attempt berdasarkan provider + provider reference.
6. Use case memvalidasi payment ID bila disediakan, amount, currency, dan status.
7. Event disimpan untuk deduplikasi.
8. Attempt dan payment diperbarui.

## Provider selection

`Resolve(method)` memilih provider untuk payment baru. `ResolveProvider(name)` mencari adapter untuk webhook attempt lama. Satu method hanya diarahkan ke satu provider pada satu waktu. Tidak ada automatic failover.

Provider name dan reference disimpan pada attempt sehingga perubahan routing tidak mengubah identitas provider attempt historis.

## Payment vs attempt

- `Payment` mewakili kewajiban pembayaran untuk invoice.
- `PaymentAttempt` mewakili satu percobaan transaksi melalui satu provider.
- Satu payment dapat memiliki beberapa attempt.
- Setiap attempt menyimpan provider, reference, idempotency key, dan status sendiri.

Saat ini create use case membuat attempt pertama. Model mendukung banyak attempt, tetapi endpoint retry/attempt baru belum tersedia.

## Transaction boundaries for real persistence

Jangan membuka transaksi DB sambil menunggu network call ke gateway.

1. Dalam transaksi DB, insert payment (jika belum ada) dan attempt `INITIATED`; simpan idempotency key.
2. Commit.
3. Panggil gateway di luar transaksi.
4. Dalam transaksi DB, simpan provider reference, instruksi, dan status.
5. Jika hasil call ambigu (misalnya timeout setelah request terkirim), tandai `UNKNOWN`; jangan langsung charge ulang.
6. Jalankan inquiry/reconciliation sebelum retry.

Untuk webhook, simpan event inbox, deduplikasi, dan perubahan status dalam satu transaksi DB. Implementasi memory sekarang belum memberikan jaminan transaksional tersebut.

## Current vs production target

| Area | Sekarang | Target produksi |
|---|---|---|
| Provider | Xendit HTTP Payment Session API + fallback mock; Midtrans/DOKU mock | API resmi per vendor |
| Persistence | In-memory | MySQL repository |
| Webhook auth | Xendit `x-callback-token`; provider lain token mock | Signature/token resmi |
| Dedupe | In-memory | Unique inbox key di DB |
| Retry | Belum ada | Controlled retry + reconciliation |
| API security | Belum ada auth | Authentication/authorization |
| Observability | Basic log | Structured log, metrics, tracing |
