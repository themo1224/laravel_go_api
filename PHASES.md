# Callcap | From scaffold to public release

[Product requirements and acceptance cases A–F](PRD.md) · [Local setup](README.md) · [Admin SPA phases](ADMIN_PHASES.md)

The current browser admin is the SPA in [`admin/`](admin/). The 70–82% notes below record the earlier Inertia reviewer UI.

Percentages mark delivery milestones. Count a phase only when its exit check passes. The starting point is a Go 1.27 scaffold pinned to `go.laravel.com v0.3.0`, a version route and starter tests. Product features below are planned.

## 0–10% · Establish a repeatable baseline (verified locally)

- [x] Verify the publication root and exclusions using a temporary Git index and clean checkout.
- [x] Check the pinned database and testing guides, registered routes and [fresh database setup](README.md#run-locally).
- [x] Add [backend and frontend CI](.github/workflows/ci.yml).

**Local verification** — Windows amd64, Go 1.27.5, Laravel for Go v0.3.0, Laravel CLI 0.5.5, Node 24.11.1, npm 11.6.2 and Docker Engine 27.5.1. Clean builds passed. PostgreSQL 16 applied three migrations. Both starter tests passed on PostgreSQL and SQLite. Go formatting, module consistency, vet, frontend type checking and lint passed. On memory-constrained Windows machines run builds sequentially with `go build -p 2 .`. Link the first hosted run here after publication.

## 10–20% · Prove the integration path (verified locally)

- [x] Record the [integration decision](INTEGRATION.md), PostgreSQL transaction boundary and conditions for splitting the service.
- [x] Diagram trust boundaries, bypass paths and provider credential ownership.
- [x] Verify the [simulator](callcap/simulator/) with fixed pricing, independent durable receipts, lookup, request counts and controlled failures.

**Exit** — Demonstrate success, definitive rejection and a lost response after billing. Repeating an ID produces a single billable effect.

## 20–35% · Establish ownership and delegated access (verified locally)

- [x] Migrate tenants, agents, credential verifiers, grants and admin roles. Seed two tenants, an admin and a reader. Provide [disposable demo credentials](README.md#try-delegated-access) through local setup.
- [x] Implement authentication, validation and policy checks. [HTTP tests](callcap/tests/feature/access_test.go) cover forbidden fields, missing grants, revoked keys and read-only access.

**Exit** — Run the authorization matrix through HTTP. Assert rejected requests never reach the simulator. Complete D once execution reads exist.

## 35–55% · Make the budget race safe (verified locally)

- [x] Add period balances, executions and append-only ledger records. Define unique keys, foreign keys and nonnegative balance constraints. Inject a clock for rollover tests.
- [x] Implement one admission transaction. Claim the request key, handle replay, create or lock the period balance, check funds and commit a hold or denial. Define a consistent lock order for policy edits.
- [x] Connect the simulator after commit. Settle confirmed outcomes transactionally. Build a ledger-to-balance comparison command.
- [x] Exercise A, B, D and E on PostgreSQL, including [20 contention runs](contention.txt), exact fit, one cent short, zero limit and rollback before dispatch.

**Exit** — Save test output showing execution counts, provider effects and ledger totals. Repeat contention tests 20 times. Investigate every mismatch before adding UI.

## 55–70% · Recover interrupted calls (verified locally)

- [x] Persist dispatch state. Scan stale executions with a scheduled command. Use a bounded claim so competing workers can recover abandoned work. Retry dispatch only when provider deduplication remains valid.
- [x] Handle crashes before dispatch, after billing and during settlement. Keep unknown charges held. Surface oldest hold age, lookup failures and reconciliation outcomes.
- [x] Write an [operator procedure](RECOVERY.md) for a stuck hold, including receipt lookup and an escalation path when proof is unavailable.

**Local verification** — PostgreSQL recovery tests covered crashes before dispatch, after billing with a simulator reopen, and during a rolled-back settlement. A missing provider answer left 25¢ held. Two competing reconcilers produced `status=succeeded terminal=1 held=0 spent=25 requests=1 bills=1`. Repeating settlement left one terminal event and unchanged totals.

**Exit** — Run C with process restarts and competing reconcilers. Show that a repeated settlement changes neither totals nor the count of terminal events.

## 70–82% · Let a reviewer investigate a charge (verified locally)

- [x] Build Inertia React pages for balances, limits, agent grants and execution history. Include permission errors, empty states, accessible labels and keyboard navigation.
- [x] Show the original price, hold and final movement together. Give an uncertain execution a visible next action. Audit policy changes.
- [x] Add a Playwright journey for a cap change, denied call, ledger lookup and reader restrictions.

**Local verification** — Signed in as admin, opened `ex_TUCICX3KLZQBWBVSI44PJMVDKY` and read tenant `south`, decision `budget_exceeded (denied)`, original price `$0.25` and a zero hold/spent movement without SQL. The Playwright journey changed the south cap, denied a worker call, looked up that execution and confirmed reader policy controls were absent. HTTP tests covered held receipt lookup, reader 403 writes and policy-change audit rows.

**Exit** — Hand a reviewer a request ID. They can identify the tenant, decision and financial effect without SQL or application logs.

## 82–94% · Measure and package (verified locally)

- [x] Ship Compose with health checks, migrations, explicit demo seeding and a documented reset for disposable data. Keep fault controls out of normal deployments.
- [x] Run Go race detection on a supported CI runner and repeat the PostgreSQL suite. Review credential handling, tenant boundaries and log redaction against the threat model.
- [x] Benchmark one busy tenant versus many tenants at equal concurrency. Publish hardware, versions, dataset, duration, request mix, throughput, p50/p95/p99 admission latency, errors and lock waits. Separate provider time and expected denials.

**Local verification** — Clean Compose volumes started healthy in 29s after the image was built. `db:seed demo` failed without `CALLCAP_SEED_DEMO=1`. After seeding, 100 north calls produced 4 successes and 96 denials. Admin opened `ex_ASDZKTV5LOFICAMORC5ASOAZTI` and read tenant `north`, decision `budget_exceeded (denied)`, original price `$0.25` and a zero hold/spent movement. From healthy start through that lookup the reviewer path stayed under ten minutes. PostgreSQL contention passed 20 times, including a second tenant spend. The [benchmark](BENCHMARK.md) recorded busy-tenant throughput 42.4 rps versus 80.8 rps across 32 tenants. CI now repeats the PostgreSQL suite under `go test -race`.

**Exit** — Complete F on a clean machine. Publish raw results and reproduction commands. Explain the cost of serializing a busy tenant and any unresolved limitations.

## 94–100% · Publish the evidence

- [x] Replace the starter introduction with the problem, architecture diagram, quickstart, example request and links to tests, design decisions, benchmark and recovery guide.
- [ ] Record a 90-second demo. Show the $1 cap, run 100 calls, inspect a denial, replay a success and reconcile a lost response. Keep the simulator label visible.
- [ ] Review licensing and public files, rerun A–F on the release commit and tag the verified preview. Link the exact commit from the case study.

**Exit** — A hiring manager can see the outcome in one minute. An engineer can reproduce it and trace a request from route to transaction to ledger.

## LinkedIn positioning

**While building** — “I’m building Callcap in Laravel for Go to explore how concurrent AI workers can share a customer budget safely. My first test gives 100 calls a single dollar to spend.”

**After verification** — Replace the question with observed counts, link the run and describe one failure you fixed. Name the simulated provider and test environment. Reserve customer savings and production reliability claims for measured deployments.
