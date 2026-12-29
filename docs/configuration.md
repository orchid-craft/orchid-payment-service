# Configuration

## Runtime source

Konfigurasi dimuat melalui `config.GetLocalConfig()` (Orchid Starter, `.env` + `env.Parse`) dan `config.LoadPaymentConfigFromEnv()` yang dipanggil dari `internal/bootstrap/container/payment.go`. `.env.example` adalah template lokal. `config/payment.go` berisi tipe, validasi, dan loader env, sedangkan `config/payment.example.yaml` hanya contoh konseptual; YAML belum di-parse otomatis oleh executable.

Variabel aplikasi umum (port, host, MySQL/Redis/Elasticsearch/RabbitMQ, logger) mengikuti `.env.example` Orchid Starter. Untuk local run tanpa infrastruktur nyata, `USE_MOCK_CONNECTION=true` memakai koneksi mock.

## Environment variables

| Variable | Default | Fungsi |
|---|---|---|
| `APP_HOST` | `0.0.0.0` | Host HTTP (Orchid Starter) |
| `APP_PORT` | `8080` | Port HTTP |
| `PAYMENT_DEFAULT_CURRENCY` | `IDR` | Currency default |
| `PAYMENT_ROUTE_QRIS` | `xendit` | Provider QRIS |
| `PAYMENT_ROUTE_VA` | `midtrans` | Provider VA |
| `PAYMENT_ROUTE_CC` | `doku` | Provider CC |
| `PAYMENT_ROUTE_KKI` | `xendit` | Provider KKI |
| `PAYMENT_ROUTE_BPD` | `midtrans` | Provider BPD |
| `PAYMENT_ROUTE_EWALLET` | `xendit` | Provider E-Wallet |
| `XENDIT_SECRET_KEY` | kosong | Jika diisi, adapter memanggil Xendit Payment Session API; jika kosong memakai mock gateway |
| `XENDIT_CALLBACK_TOKEN` | fallback `XENDIT_MOCK_WEBHOOK_TOKEN` | Token verifikasi header `x-callback-token` |
| `XENDIT_BASE_URL` | `https://api.xendit.co` | Base URL API Xendit |
| `XENDIT_COUNTRY` | `ID` | Negara transaksi untuk Payment Session |
| `XENDIT_EWALLET_CHANNEL` | `OVO,DANA,GOPAY,SHOPEEPAY,LINKAJA` | Daftar channel e-wallet dipisah koma |
| `XENDIT_MOCK_WEBHOOK_TOKEN` | `xendit-local-token` | Token webhook mock Xendit |
| `MIDTRANS_MOCK_WEBHOOK_TOKEN` | `midtrans-local-token` | Token webhook mock Midtrans |
| `DOKU_MOCK_WEBHOOK_TOKEN` | `doku-local-token` | Token webhook mock DOKU |
| `MOCK_WEBHOOK_TOKEN` | `local-mock-token` | Token webhook mock generik |

Provider route yang dikenali: `xendit`, `midtrans`, `doku`, `mock`. Nilai route dinormalisasi ke lowercase.

## Change routing

Contoh semua method menggunakan DOKU mock:

```bash
export PAYMENT_ROUTE_QRIS=doku
export PAYMENT_ROUTE_VA=doku
export PAYMENT_ROUTE_CC=doku
export PAYMENT_ROUTE_KKI=doku
export PAYMENT_ROUTE_BPD=doku
export PAYMENT_ROUTE_EWALLET=doku
```

Router dibuat saat startup. Restart service setelah mengubah environment; hot reload belum tersedia.

## Run with .env

```bash
cp .env.example .env
set -a
. ./.env
set +a
go run ./cmd/api
```

## YAML example

```yaml
payment:
  default_currency: IDR
  providers:
    xendit: { enabled: true }
    midtrans: { enabled: true }
    doku: { enabled: true }
  routing:
    QRIS: xendit
    VA: midtrans
    CC: doku
    KKI: xendit
    BPD: midtrans
    EWALLET: xendit
```

Untuk memakai YAML saat runtime, implementasikan loader dan panggil dari bootstrap.

## Security

- Token default hanya untuk local development.
- Jangan commit `.env` atau credential.
- Jangan gunakan token mock sebagai secret production.
- Gunakan secret manager atau environment injection yang aman untuk credential asli.
- Jangan log token, authorization header, signature, atau data customer yang tidak diperlukan.
