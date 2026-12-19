# Callcap — Tenant Spend Lock

Callcap is a **Laravel for Go** project in development for enforcing per-tenant AI tool-call budgets.

[Product requirements](PRD.md) · [0–100% engineering roadmap](PHASES.md)

## Layout

| Path | Role |
|---|---|
| [`callcap/`](callcap/) | The app — Laravel for Go (API, budget gate, ledger, Inertia + React admin) |
| [CI](.github/workflows/ci.yml) | Backend and frontend verification |

There is no separate PHP Laravel app, no separate Go gateway, and no separate admin SPA. Admin UI lives inside `callcap` (Inertia + React).

## Prerequisites

- Go **1.27+**
- Node.js 24.11+ within the 24.x line and npm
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
npm ci
go run . migrate
laravel dev
```

Open [the welcome page](http://127.0.0.1:8000/). Check health at `GET /up` and the installed framework version at `GET /api/version`. Stop the server with Ctrl+C and the disposable database with `docker stop callcap-dev`.

## Verify a change

Run from `callcap/` with PostgreSQL running. Framework tests create numbered sibling databases, so use a local role with permission to create databases. Existing SQLite setups can still run scaffold tests with `DATABASE_URL=sqlite:storage/database.sqlite`. Budget concurrency tests will require PostgreSQL.

```bash
go run . route:list
go mod tidy -diff
go vet ./...
go test -count=1 ./...
npm run types:check
npm run check
npm run build
```

## Product direction

Callcap puts hard budgets, delegated permissions, and an auditable ledger on AI tool calls made on behalf of a customer tenant — so AI features cannot silently destroy SaaS margins.

The publication root is this directory, alongside `callcap/` and `.github/`. Local planning notes, pitch drafts, databases and secrets stay outside the published files.
