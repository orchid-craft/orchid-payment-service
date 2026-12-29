# Development and testing

## Requirements

- Go 1.27.5+
- Git
- cURL untuk smoke test

Saat ini module menggunakan standard library Go dan tidak memerlukan database untuk menjalankan mock API.

## Local run

```bash
cp .env.example .env
set -a && source .env && set +a
go run ./cmd/api
```

Health/readiness endpoint khusus belum tersedia. Untuk smoke test, gunakan create payment.

## Test commands

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## Recommended coverage

### Domain
- validasi method yang didukung;
- amount harus positif;
- currency tiga karakter;
- status transition valid/invalid.

### Use case
- create valid;
- invoice duplicate dengan payload sama;
- invoice duplicate dengan amount/method/currency berbeda;
- route provider tidak ditemukan;
- provider create error;
- ambiguous error menjadi `UNKNOWN`;
- webhook success dan duplicate;
- amount/currency/reference/provider mismatch;
- callback out-of-order.

### Provider adapters
- create menghasilkan reference prefix benar;
- method mapping QRIS/VA/CC/KKI/BPD/EWALLET;
- inquiry menolak reference provider lain;
- webhook menolak token salah;
- webhook menolak provider/reference mismatch;
- status tidak dikenal dan JSON invalid ditolak.

### HTTP
- malformed JSON;
- body lebih dari 1 MiB;
- route tidak dikenal;
- response status/schema;
- webhook tanpa token;
- payment not found.

Test diletakkan dekat package yang diuji dengan suffix `_test.go`. Gunakan interface dan dependency injection agar use case dapat diuji tanpa HTTP/provider sungguhan.

## Local webhook workflow

1. Jalankan API.
2. Create payment dan simpan `payment.id`, `attempt.id`, `attempt.provider`, `attempt.provider_reference`.
3. Buat webhook body menggunakan provider/reference hasil create.
4. Kirim ke `/webhooks/{provider}`.
5. GET payment untuk memeriksa status.

Jangan hardcode ID yang dibuat runtime. Ambil dari response create.

## Conventions

- Adapter mengurus komunikasi dan mapping vendor.
- Use case mengatur alur bisnis.
- Domain tidak mengetahui JSON vendor atau HTTP.
- Gunakan `context.Context` untuk operasi yang dapat dibatalkan.
- Tambahkan compile-time interface assertion pada adapter.
- Jangan mencatat credential, token, signature, atau payload sensitif.
