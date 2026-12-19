# Callcap integration decision

Keep worker API, Inertia admin and settlement in one Laravel for Go process. They share authorization rules and one PostgreSQL database. This lets a limit edit and an admission lock the same tenant and month without coordinating two services. A slow provider can still occupy application capacity. Consider separating dispatch if measured queue delays hurt API latency or provider credentials need a dedicated security boundary. Keep admission and balance ownership together and hand off committed execution IDs through a durable outbox if that happens.

## Trust boundaries

```text
Worker (agent bearer key) ── HTTPS ──┐
                                     │    private database connection
                                     ├─► Laravel for Go ──► PostgreSQL
Admin / reader (token) ──── HTTPS ───┘         │            budgets, ledger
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

## Reproduce the provider contract

From `callcap/` run `go test -v -count=1 ./tests/simulator`. Tests use temporary files and no network. Success and lost response each leave one 25¢ receipt after reopening. Rejection stays free on replay. Two connections sharing a file issue 100 requests for one ID and produce one bill. Lookups do not increment the dispatch counter. PostgreSQL admission and recovery are later milestones.
