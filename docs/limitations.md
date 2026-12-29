# Limitations and production readiness

Dokumen ini membedakan fitur yang tersedia dari pekerjaan yang masih diperlukan.

## Current implementation

| Area | Current state |
|---|---|
| Xendit | Payment Session API (`/sessions`) saat `XENDIT_SECRET_KEY` diisi; fallback mock lokal saat kosong |
| Midtrans/DOKU | Mock adapters memakai `mockkit` |
| Generic mock | Tersedia |
| Provider routing | Satu provider per method saat startup |
| Payment create/read | Tersedia |
| Mock webhook | Tersedia |
| Persistence | In-memory |
| MySQL schema | Draft migration saja |
| MySQL repository | Belum ada |
| Retry/second attempt endpoint | Belum ada |
| Reconciliation worker | Belum ada |
| Refund use case | Belum ada |
| Real provider API calls | Xendit Payment Session API tersedia; Midtrans/DOKU belum |
| Real webhook verification | Xendit `x-callback-token`; Midtrans/DOKU masih token mock |
| API authentication/rate limit | Belum ada |
| Production observability | Belum ada |

## Known caveats

1. Data in-memory hilang saat proses restart.
2. Mock inquiry selalu mengembalikan `PENDING`; webhook digunakan untuk simulasi status terminal.
3. Mock token hanya perbandingan string header, bukan signature kriptografis.
4. YAML config hanya contoh; runtime membaca environment variable melalui `config` dan container.
5. Payment di-wire melalui `internal/bootstrap/container`; aplikasi masih memakai store in-memory.
6. SQL migration dan domain ID belum selaras: migration numeric, domain string.
7. Atomicity webhook belum dijamin seperti transaksi DB; inbox event dan perubahan payment harus atomik.
8. Idempotency perlu request fingerprint dan unique constraint persisten. Jalur existing invoice saat ini mengembalikan payment jika amount/currency/method cocok tanpa membandingkan idempotency key baru.
9. Retry attempt belum diekspos walaupun model mendukung multiple attempts.
10. Status transition perlu aturan monotonic/terminal lebih ketat untuk callback out-of-order dan concurrent.

## Recommended roadmap

### Phase 1 — Stabilize core
- Tegaskan kontrak API dan error response.
- Tegaskan uniqueness invoice dan semantik idempotency.
- Tambahkan state transition policy dan tests.
- Tambahkan request validation, API authentication, rate limiting.

### Phase 2 — Durable persistence
- Putuskan ID strategy (string/UUID atau BIGINT), selaraskan domain, SQL, repository.
- Implementasikan MySQL `PaymentStore`.
- Buat transaksi untuk payment + attempt.
- Buat webhook inbox dengan unique dedupe key dan atomic processing.
- Tambahkan integration tests dengan database.

### Phase 3 — Real provider integration
- Implementasikan API resmi Xendit, Midtrans, DOKU sesuai dokumentasi versi yang digunakan.
- Tambahkan credential management, timeout, retry policy, idempotency, signature verification, status mapping.
- Tambahkan provider contract tests dan sandbox tests.
- Jangan gunakan mock header/token di production.

### Phase 4 — Operations
- Reconciliation worker untuk attempt `UNKNOWN`/pending.
- Expiry handling dan scheduled jobs.
- Structured logging, metrics, tracing, dashboards, alerting.
- Audit trail, data retention, secret rotation, incident runbook.
- Load, concurrency, dan failure testing.

## Production gate

Jangan aktifkan pembayaran sungguhan sampai provider API dan webhook signature resmi tersedia, persistence durable/transaksional, idempotency dan duplicate callback teruji, reconciliation aman, secret dikelola dengan benar, serta API access control dan monitoring tersedia.
