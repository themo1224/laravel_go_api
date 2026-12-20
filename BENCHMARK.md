# Callcap tenant benchmark

This run compares one busy tenant with many tenants at the same concurrency. Admission latency is the full `Execute` path: lock, hold, simulator dispatch and settlement. Provider time is the simulator `Execute` call alone. `budget_exceeded` counts as an expected denial. Unexpected statuses and errors are counted separately.

## Reproduction

Use a disposable migrated PostgreSQL database. From `callcap/`:

```powershell
$env:CALLCAP_BENCH_DB = "postgres://callcap:local_only@127.0.0.1:55432/callcap?sslmode=disable"
try { go test -count=1 -v -run TestTenantBenchmark ./tests/feature } finally { Remove-Item Env:CALLCAP_BENCH_DB }
```

The harness skips unless `CALLCAP_BENCH_DB` is set. It creates synthetic tenants with a high monthly cap so the mix is successful paid calls, then runs 32 workers for 12 seconds per dataset.

## Environment

| Item | Value |
|---|---|
| Hardware | 13th Gen Intel Core i5-13420H, 16 GB RAM, Windows amd64 |
| Go | 1.27.5, GOMAXPROCS 12 |
| Laravel for Go | 0.3.0 |
| PostgreSQL | 16, disposable local container on `127.0.0.1:55432` |
| Node / npm | 24.11.1 / 11.6.2 |
| Docker Engine | 27.5.1 |
| Dataset | 1 tenant vs 32 tenants, 32 workers, 25¢ `enrich_contact` |
| Duration | 12s per dataset |
| Request mix | unique keys, healthy simulator, high cap |

Raw output: [benchmark.txt](benchmark.txt)

## Results

| Dataset | Requests | Succeeded | Expected denials | Errors | Throughput | Admission p50 / p95 / p99 | Provider p50 / p95 / p99 | Lock waits max / mean |
|---|---:|---:|---:|---:|---:|---|---|---|
| One busy tenant | 509 | 509 | 0 | 0 | 42.4 rps | 703 / 1408 / 1753 ms | 11 / 32 / 47 ms | 8 / 7.6 |
| 32 tenants | 970 | 970 | 0 | 0 | 80.8 rps | 305 / 1118 / 1552 ms | 256 / 1058 / 1481 ms | 0 / 0 |

## Serialization cost

A busy tenant serializes admissions on one PostgreSQL row lock. In this run that cut throughput from 80.8 rps to 42.4 rps and raised p50 admission latency from 305 ms to 703 ms. Lock-wait samples stayed near 8 waiters on the busy tenant and at 0 when each worker had its own tenant.

Many tenants still share one in-process SQLite simulator with a single connection, so provider p50 rose to 256 ms under cross-tenant concurrency. That cost is outside the tenant budget lock. A live provider would replace that file lock with network time.

## Limitations

The simulator is in-process and labeled as a demo provider. Compose preview binds localhost HTTP without TLS. These numbers are from one Windows laptop against disposable PostgreSQL, not a production capacity claim. Expected denials were zero here because the cap was high; contention test A remains the denial mix.
