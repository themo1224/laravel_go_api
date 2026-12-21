# Callcap integration decision

Keep the worker API, admin JSON API and settlement in one Laravel for Go process. The browser admin is a separate SPA that calls those JSON routes. They share authorization rules and one PostgreSQL database. This lets a limit edit and an admission lock the same tenant and month without coordinating two services. A slow provider can still occupy application capacity. Consider separating dispatch if measured queue delays hurt API latency or provider credentials need a dedicated security boundary. Keep admission and balance ownership together and hand off committed execution IDs through a durable outbox if that happens.

## Trust boundaries

```text
Worker (agent bearer key) ── HTTPS ──┐
                                     │    private database connection
                                     ├─► Laravel for Go ──► PostgreSQL
Admin SPA / reader (token) ─ HTTPS ──┘         │            budgets, ledger
                                               │ after commit, execution ID
                                               ▼
                                     Test provider simulator
                                     independent SQLite receipts
```

Treat both clients as untrusted. Derive tenant and grants from the active worker key, check permissions again on replay and resolve price and destination server-side. Check operator roles on every admin action. Readers cannot change grants, change limits or trigger recovery. Neither client gets database access or fault controls.

The simulator needs no provider secret. For a live integration the operator must restrict the provider credential to server-side dispatch and remove direct worker access. A worker with its own provider key or another unrestricted proxy can bypass Callcap entirely. Restrict outbound access accordingly. The guarantee covers only calls routed through this gate with an enforceable maximum price.

## Transaction boundary

1. In PostgreSQL claim the scoped idempotency key, return existing decisions on replay, and lock the tenant-period balance for new work. Commit the execution, price snapshot and hold with its ledger entry, or record denial. Never dispatch after rollback or denial.
2. Outside the transaction send the stable execution ID. The simulator commits its receipt independently, even when it drops the reply.
3. In a new transaction settle once. Move held funds to spent on success or release on definitive rejection. A timeout or missing receipt leaves the hold intact pending lookup. A settlement rollback cannot erase a provider charge.
4. Persist dispatch and claim state on the execution. A scheduled reconciler claims a bounded batch of stale holds, looks up the independent receipt and settles once. Retry dispatch only while provider deduplication remains valid. Never release a hold by age.

## Reproduce the provider contract

From `callcap/` run `go test -v -count=1 ./simulator`. Tests use temporary files and no network. Success and lost response each leave one 25¢ receipt after reopening. Rejection stays free on replay. Two connections sharing a file issue 100 requests for one ID and produce one bill. Lookups do not increment the dispatch counter.

Admissions and cap edits lock the tenant first and then the UTC period balance. This serializes first use of a month with edits to the default cap. Admission checks the agent-scoped key under that lock, including replay. Settlement locks the execution then updates its original balance. It never requests the tenant lock. Recovery claims use `SKIP LOCKED` so competing reconcilers can take abandoned work without waiting on an in-flight lease. [PostgreSQL test results](contention.txt) cover admission races. [Stuck-hold recovery](RECOVERY.md) covers lookup and escalation.

## Credential, tenant and log review

Worker and operator secrets are high-entropy `crypto/rand.Text()` values. Callcap stores an unsalted SHA-256 verifier and looks up the hash. That is enough for these random tokens. Demo seeding prints the four secrets once on stdout and only when `CALLCAP_SEED_DEMO=1` and `APP_ENV=local`. Compose does not bake tokens or `APP_KEY` into the image. The preview stack generates `APP_KEY` on first start, sets `APP_DEBUG=false` and encrypts database sessions.

A worker credential names one agent and one tenant. Callers cannot supply tenant, price or callback fields. Execution reads are scoped to the issuing agent. Cross-tenant IDs return 404. Admin and reader roles are workspace-wide: they can inspect every tenant and cannot act as workers. Readers cannot change grants, change limits or trigger recovery. Grant edits do not take the tenant budget lock because they do not move funds. After one tenant is exhausted, another tenant can still spend.

Product paths do not log bearer tokens, raw tool inputs or provider bodies. The ledger stores a fingerprint, not `contact_id`. Framework request logs record method, path and status. Debug query logs keep SQL placeholders without bound values. `GET /api/version` and `GET /up` stay unauthenticated. Live dispatch stays on the healthy simulator. Fault modes remain test injections.

Preview limits: Compose is localhost HTTP without TLS, the simulator runs in-process, and leftover scaffold tables such as `users` are unused by Callcap auth.
