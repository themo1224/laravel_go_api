# Callcap — Tenant Spend Lock

Callcap is a **Laravel for Go** project in development for enforcing per-tenant AI tool-call budgets.

[Product requirements](PRD.md) · [0–100% engineering roadmap](PHASES.md) · [Admin SPA phases](ADMIN_PHASES.md) · [Stuck-hold recovery](RECOVERY.md) · [Benchmark](BENCHMARK.md)

## Layout

| Path | Role |
|---|---|
| [`callcap/`](callcap/) | The app — Laravel for Go (API, budget gate, ledger) |
| [`admin/`](admin/) | Browser admin — shadcn/Vite SPA talking to the JSON API |
| [`compose.yaml`](compose.yaml) | Disposable preview stack with health checks |
| [CI](.github/workflows/ci.yml) | Backend, admin, and reviewer-journey verification |

There is no separate PHP Laravel app and no separate Go gateway. The reviewer admin is the SPA in `admin/`.

## Prerequisites

- Go **1.27+**
- Node.js 24.11+ within the 24.x line, npm, and pnpm 12
- Docker for PostgreSQL 16
- [Laravel CLI](https://laravel.com/go/docs/installation) for the development server

## Run locally

From a fresh checkout, use PowerShell. The disposable container binds to localhost only. Its credentials are for local development. Stopping it deletes its data.

```powershell
docker run --name callcap-dev --rm -d -p 127.0.0.1:55432:5432 -e POSTGRES_USER=callcap -e POSTGRES_PASSWORD=local_only postgres:16-alpine
docker exec callcap-dev pg_isready -U callcap
```

Wait for “accepting connections” before migrating. Keep any existing .env and app key. For an existing installation, compare DATABASE_URL with .env.example and confirm the target before running migrations.

```powershell
cd callcap
if (!(Test-Path .env)) {
    Copy-Item .env.example .env
    go run . key:generate
}
go run . migrate
go run .
```

In a second terminal, start the admin SPA:

```powershell
cd admin
if (!(Test-Path .env)) { Copy-Item .env.example .env }
npx pnpm@12.23.0 install
npx pnpm@12.23.0 dev
```

Open [the admin sign-in page](http://127.0.0.1:5173/sign-in). Check health at `GET /up` and the installed framework version at `GET /api/version`. Stop the servers with Ctrl+C and the disposable database with `docker stop callcap-dev`.

## Run with Compose

From the publication root, build and start PostgreSQL, the API, the admin SPA, and the scheduler. The API image builds Go from vendored modules. The admin image builds the SPA and serves it on localhost port 4173. Migrations run before the API serves traffic. Demo data is not seeded automatically. The stack binds the API and admin to localhost only. Credentials below are disposable.

```powershell
docker compose up --build -d
docker compose run --rm -e CALLCAP_SEED_DEMO=1 app db:seed demo
```

Save the four printed bearer tokens privately. Open [the admin sign-in page](http://127.0.0.1:4173/sign-in). Check health at `GET /up`. The scheduler runs `executions:reconcile` every minute. Fault modes stay in tests; the running app always uses the healthy simulator.

Reset only disposable Compose data:

```powershell
docker compose down -v
```

That drops the ledger, sessions and independent provider receipts. Do not run it against a retained install.

### Complete F with Compose

After seeding, send 100 distinct authorized north calls at 25¢ against the $1 cap. Four succeed and 96 return `budget_exceeded`. Sign in as admin, open a denied execution and identify the tenant, decision and financial effect without SQL.

```powershell
$token = "<north-token>"
Set-Content -Path "$env:TEMP\callcap-f.json" -Value '{"tool":"enrich_contact","input":{"contact_id":"demo_42"}}' -NoNewline
1..100 | ForEach-Object {
  curl.exe -s -o NUL -w "%{http_code}`n" -X POST http://127.0.0.1:8000/api/v1/executions `
    -H "Authorization: Bearer $token" -H "Idempotency-Key: f-$_" -H "Content-Type: application/json" `
    --data-binary "@$env:TEMP\callcap-f.json"
}
```

## Try delegated access

After migration, run this once from `callcap/` on a fresh disposable database with `APP_ENV=local`. Save the four randomly generated bearer tokens privately. Only verifiers are stored.

```powershell
$env:CALLCAP_SEED_DEMO = "1"
try { go run . db:seed demo } finally { Remove-Item Env:CALLCAP_SEED_DEMO }
```

`db:seed demo` fails unless `CALLCAP_SEED_DEMO=1` and `APP_ENV=local`.

Send `Authorization: Bearer <token>` to the worker and admin JSON APIs. Sign in to the browser admin with the admin or reader token.

| Route | Access and JSON body |
|---|---|
| GET /api/v1/admin/me | Admin and reader can read their operator id and role. |
| GET /api/v1/admin/balances | Admin and reader can read period balances, policy changes, and `can_edit`. |
| GET /api/v1/admin/grants | Admin and reader can list agents and their enrich_contact grants across both tenants. |
| PUT /api/v1/admin/grants | Admin only. Send `{"agent_id":"north-worker","tool":"enrich_contact","granted":false}`. Use true to restore access. |
| GET /api/v1/admin/executions | Admin and reader can filter the ledger by tenant, outcome, execution ID, and page. |
| GET /api/v1/admin/executions/{id} | Admin and reader can read one execution, its ledger movements, and a held receipt lookup. |
| POST /api/v1/executions | North or south worker with a grant. Supply an Idempotency-Key header and `{"tool":"enrich_contact","input":{"contact_id":"demo_42"}}`. |
| GET /api/v1/executions/{id} | The issuing worker must still have a valid key and grant. |
| PUT /api/v1/admin/tenants/{tenant}/limit | Admin only. Send `{"limit_cents":100}` for north or south. The new limit applies this UTC month and carries forward. |

Fresh demo tenants each start with $1. Existing tenants without a limit start at zero. Each simulated success costs 25¢. Use four distinct keys to spend $1. A fifth returns 409. Reusing the same key and input returns the original decision even after a limit change. A changed input returns 409. A 202 leaves funds held pending confirmation. Run `go run . executions:reconcile` to recover stale holds. A missing provider answer keeps the hold.

The demo provider writes independent receipts to `callcap/storage/provider.sqlite`. Run `go run . ledger:check` from `callcap/` to compare held and spent cents with ledger totals. Look up one receipt with `go run . provider:lookup <execution-id>`. The [stuck-hold procedure](RECOVERY.md) covers lookup failures and escalation when proof is unavailable.

### Review a charge in the admin

Open the admin sign-in page and click **Admin demo** or **Reader demo** for local review. Balances shows period balances, Grants shows agent grants, and Executions filters the ledger by tenant, outcome and execution ID. Open an execution to see tenant, decision, original price, hold and settlement together. A held execution shows the receipt lookup and the next recovery step. The one-click sign-in endpoint is available only in the local environment.

Build the SPA, then run the reviewer journey from `callcap/` after `npx playwright install chromium`:

```powershell
cd ../admin
npx pnpm@12.23.0 build
cd ../callcap
npm ci
npm run test:e2e
```

The journey signs in as admin, lowers a cap, denies a worker call, opens that execution in the ledger, then signs in as reader and confirms policy controls are absent. `npm run test:e2e` rebuilds the database, so use a disposable local database.

### Reproduce the contention tests

Use a **disposable migrated PostgreSQL database**. This opt-in test commits synthetic tenants and ledger rows directly to the specified database so concurrent transactions can see each other. Run from `callcap/` with the local container above.

```powershell
$env:CALLCAP_RACE_DB = "postgres://callcap:local_only@127.0.0.1:55432/callcap?sslmode=disable"
try { go test -count=20 -v -run TestBudgetRace ./tests/feature } finally { Remove-Item Env:CALLCAP_RACE_DB }
```

See the [20-run output](contention.txt). Each run reports tenant ledger totals in cents and cumulative simulator counts for the distinct calls, a second tenant spend, duplicate calls and cap edit race.

### Reproduce the tenant benchmark

```powershell
$env:CALLCAP_BENCH_DB = "postgres://callcap:local_only@127.0.0.1:55432/callcap?sslmode=disable"
try { go test -count=1 -v -run TestTenantBenchmark ./tests/feature } finally { Remove-Item Env:CALLCAP_BENCH_DB }
```

See [BENCHMARK.md](BENCHMARK.md) for hardware, percentiles, lock waits and the busy-tenant serialization cost.

## Verify a change

Run from `callcap/` with PostgreSQL running. Framework tests create numbered sibling databases, so use a local role with permission to create databases. SQLite can run the non-PostgreSQL tests with `DATABASE_URL=sqlite:storage/database.sqlite`.

```bash
go run . route:list
go mod tidy -diff
go vet ./...
go test -count=1 ./...
```

Then from `admin/`:

```bash
npx pnpm@12.23.0 lint
npx pnpm@12.23.0 build
```

Then from `callcap/`:

```bash
npx playwright install chromium
npm run test:e2e
```

## Product direction

Callcap puts hard budgets, delegated permissions, and an auditable ledger on AI tool calls made on behalf of a customer tenant — so AI features cannot silently destroy SaaS margins.

The publication root is this directory, alongside `callcap/`, `admin/`, and `.github/`. Local planning notes, pitch drafts, databases and secrets stay outside the published files.
