# ZelqoPay backend

Laravel Go API for the ZelqoPay wallet. It owns authentication, the double-entry ledger, Paystack or mock funding, withdrawals, KYC storage, admin operations, branded email, and the Docker Compose stack for local demo.

## Stack

- Laravel Go v0.5
- Go 1.27
- PostgreSQL on Supabase or the MacBook locally, or RDS / any managed Postgres in deployment
- Redis (cache, rate limits, queue)
- Laravel local disk for KYC files on this MacBook, S3 when deployed
- Resend for outbound email, with the `log` mailer as the local fallback

Every application `id` and foreign key is a UUID v7. Money is `int64` kobo.

PostgreSQL and object storage stay outside Compose. Compose runs Redis, Mailpit, the API, the worker, the scheduler, and Nuxt.

## Identity

`users` stores:

| Column | Required | Notes |
| --- | --- | --- |
| `firstname` | yes | |
| `middlename` | no | Nullable |
| `lastname` | yes | |
| `email` | email or phone | Unique when present |
| `phone` | email or phone | Stored in E.164 after validation |

Phone validation accepts:

- International numbers that start with `+`, for example `+2348012345678`
- Nigerian local numbers without `+`, for example `08031234567`

Nigerian local numbers are normalized to `+234...` before they are saved. Login and transfers look up both the typed value and the normalized value.

## CORS

Browser apps such as Nuxt call the API from another origin, so `HandleCORS` answers `/api/*` preflight requests. Set `CORS_ALLOWED_ORIGINS` to a comma-separated list. The local default includes Nuxt on `3000`, `3001`, and the Docker port `3100`, for both `localhost` and `127.0.0.1`.

Native Flutter apps do not send an `Origin` header, so CORS does not apply to Android, iOS, macOS, or Windows wallet requests.

## Auth

First-party clients call `/api/v1`. Paystack can still post to `/api/webhooks/paystack`.

- `POST /api/v1/auth/register` with `firstname`, `lastname`, optional `middlename`, `email` and/or `phone`, and `password`
- `POST /api/v1/auth/login` with email or phone plus password
- `POST /api/v1/auth/otp/request` and `POST /api/v1/auth/otp/verify` for email OTP login
- Authenticated routes use `Authorization: Bearer <token>`

OTP codes are 6 digits, hashed, expire in 10 minutes, and allow 5 attempts.

Bearer lookup uses the unique `token_hash`. `last_used_at` is written at most once every 5 minutes so authenticated traffic does not update the token row on every request.

## Wallet API

Authenticated user routes include:

- `GET /api/v1/me`, `GET /api/v1/wallet`
- `GET /api/v1/transactions` with `page`, `per_page`, `type`, `status`, `from`, `to`, `q`
- `POST /api/v1/funding`, `GET /api/v1/funding/{id}`
- `POST /api/v1/transfers`
- `GET|POST /api/v1/bank-accounts`, `POST /api/v1/withdrawals`
- `GET|POST /api/v1/kyc`
- `GET /api/v1/notifications` with the same page filters

Admin routes under `/api/v1/admin` require an admin token:

- users, transactions, KYC, audit logs, and reconciliation runs are paginated and filterable
- reverse and retry a transaction
- approve or reject KYC
- ingest a settlement report and run reconciliation

List responses use Laravel pagination metadata: `data`, `current_page`, `last_page`, `per_page`, `total`.

Wallet reads use `cached_balance_kobo` when it is present. Transfers and withdrawals still recompute the ledger sum after `FOR UPDATE` locks. The cache is rebuilt from ledger entries on every posting.

## File storage

KYC uploads go through Laravel's filesystem API, matching the preonboarding backend:

- Local / Docker: `FILESYSTEM_DISK=local`, files land in `storage/app/private/kyc`
- Deploy: `FILESYSTEM_DISK=s3` plus `AWS_BUCKET`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_DEFAULT_REGION`

Private files are never public. `GET /api/v1/kyc/document?key=` returns a 5-minute signed URL from the active disk.

Compose bind-mounts `./storage` into `/app/storage` on the API, worker, and scheduler, so local KYC files survive container rebuilds. Keep `backend/storage/app/private` on disk; Git ignores the uploaded files and keeps the directory.

## Database

Compose does not run Postgres. Point `DATABASE_URL` and `DOCKER_DATABASE_URL` at one of:

- Supabase pooler, with `sslmode=require`. Docker uses the same remote URL.
- MacBook Postgres. Host processes use `127.0.0.1:5432`. Containers use `host.docker.internal:5432`.
- RDS or another managed Postgres in deployment.

Laravel Go accepts `postgres://` and `postgresql://`. The API rewrites `postgresql://` to `postgres://` and strips a duplicated `DATABASE_URL=` prefix if one is pasted into the value.

Create the MacBook database once:

```sql
CREATE DATABASE zelqopay;
```

The MacBook Postgres must accept TCP connections from Docker. If `pg_hba.conf` only allows local sockets, add a rule for the Docker bridge and reload Postgres.

Feature tests use `TEST_DATABASE_URL` so they stay on the MacBook Postgres even when the app is pointed at Supabase.

`DB_MAX_CONNECTIONS` defaults to 15 per process. Keep API + worker + scheduler pools under the server `max_connections`.

Production indexes live in `2026_12_23_000007_add_production_indexes`. They cover:

- wallet history by initiator or counterparty, newest first
- notification inbox by user and created time
- KYC queues by user and by status
- bank accounts by user
- pending funding expiry
- settlement line lookup and reconciliation discrepancies
- `pg_trgm` indexes for admin user search and reference / action search
- a covering ledger index for balance sums

List queries paginate with `created_at DESC, id DESC`. Reconciliation loads settlement matches with one `WHERE IN` instead of one query per line, and ledger invariant checks use a single aggregate scan.

## Mail

Mailables live in `mails/`. HTML views live in `resources/views/mails/`.

| Event | Email |
| --- | --- |
| Register | Welcome |
| OTP request | Login code |
| Funding success | Wallet funded |
| Transfer | Sent and received |
| Withdrawal | Pending, success, reversed |
| KYC | Received, verified, rejected |

Set these in `.env`:

```ini
MAIL_MAILER=resend
RESEND_API_KEY=re_xxxxxxxxx
MAIL_FROM_ADDRESS=onboarding@resend.dev
MAIL_FROM_NAME=ZelqoPay
MAIL_LOGO_URL=http://localhost:8080/logo.png
```

Tests force `MAIL_MAILER=log`. If you do not have a Resend key yet, keep `MAIL_MAILER=log` for local Compose. The worker delivers queued notification mail.

`APP_DEBUG=true` still returns `debug_code` for OTP login, and the API still queues the login email. Mail queue or send failures are logged; the OTP request still returns the usual success message.

`onboarding@resend.dev` is Resend's shared test sender. It can deliver only to the email on the Resend account, plus Resend test inboxes such as `delivered@resend.dev`. Other recipients need a verified domain and a from-address on that domain.

The logo is served from `public/logo.png`.

## Ledger

User wallets are liability accounts. Funding credits the wallet and debits `paystack_clearing`. Transfers move value between user wallets. Withdrawals debit the wallet into `payout_clearing`. Failed payouts reverse the debit. Ledger writes lock accounts in UUID order, post balanced debit and credit rows, then refresh `cached_balance_kobo`.

## Docker

Compose is in this folder. Start the MacBook Postgres first, then:

```bash
docker compose up --build
```

Services: Redis `6379`, Mailpit `8025`, API `8080`, worker, scheduler, Nuxt `3100`.

The API container runs `migrate --force` and `db:seed` on start. The web container builds from `../web`. Uploaded KYC files persist in `backend/storage`.

## Local run without the API container

```bash
docker compose up -d redis mailpit
cp .env.example .env   # if needed
go run . migrate --force
go run . db:seed
go run .
go run . queue:work
```

Point `DATABASE_URL` at the MacBook Postgres on `127.0.0.1:5432`. Keep `FILESYSTEM_DISK=local`.

## Seed accounts

Password: `password`

- `admin@zelqopay.test`
- `ada@zelqopay.test`
- `chidi@zelqopay.test`
- `bisi@zelqopay.test`

## Tests

```bash
go test ./tests/feature
```

Feature tests use `DATABASE_URL` from `.env` or the environment. Laravel creates numbered copies such as `zelqopay_test_1`, so the development database is left alone. The database user needs permission to create those copies. Tests store files on the local disk.

## Paystack

Empty `PAYSTACK_SECRET_KEY` or `PAYSTACK_MOCK=true` uses the local mock checkout and HMAC helper. Sandbox keys switch the same client to Paystack.
