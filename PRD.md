# Callcap | Tenant Spend Lock

**Proposed v1 · Self-hosted developer preview** · [Delivery plan](PHASES.md)

A support agent retries a paid enrichment tool after a timeout. Meanwhile, nine other workers are spending the same customer's last dollar. Can the platform team bound the cost and explain every decision afterward?

Callcap gives a SaaS team one place to authorize a tool call, reserve its maximum cost and inspect the outcome. The first release demonstrates this with a deterministic provider simulator. A real provider integration needs a separate review of its billing and retry guarantees.

## Who needs what

| User | Job | Evidence of success |
|---|---|---|
| Platform engineer | Integrate a worker without handing it unrestricted provider access | One authenticated request, one stable execution ID across retries |
| Workspace administrator | Limit what each tenant's agent can spend and do | Set a cap, grant a tool, revoke access and see the next request denied |
| Support engineer with read access | Explain a disputed charge | Find the execution and reconstruct its price, decision and settlement without seeing customer inputs |

**Product hypothesis.** A team that can reproduce an overspend race will value prevention enough to route paid calls through Callcap. Ask three platform engineers to run the demo and explain a timeout from the ledger. Record where they hesitate and whether they can enforce exclusive routing. Treat adoption and pricing as open questions.

## Release boundary

Use one Laravel for Go application with PostgreSQL and a separate shadcn admin SPA. Ship Docker Compose and synthetic data. Each installation serves one workspace with multiple customer tenants. Start with one fixed-price tool, USD cents and calendar months in UTC.

The cap applies to calls admitted through Callcap at a known maximum price. Direct provider access, variable charges without an enforceable ceiling, recurring vendor fees and taxes fall outside the guarantee. Defer hosted billing, marketplaces, additional currencies and distributed gateways.

## Required behavior

1. **Configure.** An admin creates a tenant, sets its current monthly limit and issues a revocable credential for one agent with explicit tool grants. Show the secret once. Store a verifier. Record who changed each grant or limit, when and the previous and new values. Refuse limits below committed plus held funds. A missing budget blocks admission. New months use the configured limit and start with zero usage.
2. **Authorize.** Derive tenant and agent from the credential. Reject caller-supplied tenant, price and callback URL fields. Check active credentials and permissions before returning any result. Revocation stops new admissions. Already admitted work may settle.
3. **Reserve.** Resolve the tool and positive price from the server catalog. Persist the execution, price snapshot, hold and ledger entry atomically before dispatch. A failed commit means no dispatch. Keep provider I/O outside the transaction.
4. **Execute.** Pass the execution ID as the simulator's deduplication key. Charge once on confirmed success. Release only on confirmed non-billable failure. Keep ambiguous outcomes held and visible until a provider lookup resolves them. Never release based on age alone.
5. **Explain.** Show cap, held, spent and available per tenant and period. Filter a paginated ledger by tenant, outcome and execution ID. Show UTC time, agent, tool, decision reason and money movements. Link unresolved holds to a status check. Readers cannot change policy or trigger reconciliation.

## Proposed API contract

Send a bearer credential and an `Idempotency-Key` with `POST /api/v1/executions`. Example body and completed response follow.

```json
{"tool":"enrich_contact","input":{"contact_id":"demo_42"}}
```

```json
{"id":"ex_42","status":"succeeded","charged_cents":25,"result":{"segment":"demo"}}
```

| HTTP | Meaning | Caller action |
|---|---|---|
| 200 | Completed or replayed success | Use stored result |
| 202 | Reserved, running or uncertain | Poll GET /api/v1/executions/{id} |
| 401 / 403 | Invalid credential or missing grant | Correct access |
| 404 | Unknown or inaccessible execution | Check ID and agent |
| 409 | key_conflict or budget_exceeded | Inspect reason. Use a fresh key for a new attempt after a limit change |
| 422 | Invalid input or missing key | Correct request |
| 502 | Confirmed non-billable provider failure | Start a new attempt with a new key |
| 503 | Admission unavailable | Retry with the same key |

Scope keys to tenant and agent across periods. Compare a fingerprint of validated, normalized tool and input. Exact retries return the existing decision or current execution state, including budget denials. Changed payloads conflict. Retain the key mapping for the lifetime of the demo data. Scope status reads to the issuing agent. Return stable machine-readable reasons and a request ID on errors.

## Accounting contract

For each tenant and original admission month, **available = limit − held − spent**. All four values must remain nonnegative. Use checked integer arithmetic. A late settlement belongs to its original month.

| Event for price P | Held delta | Spent delta |
|---|---:|---:|
| Reserve | +P | 0 |
| Confirm success | −P | +P |
| Confirm no charge | −P | 0 |
| Deny, mark uncertain or replay | 0 | 0 |

Serialize admissions and limit edits on the same tenant-period balance in PostgreSQL. Enforce unique request identity and one terminal transition per execution. Update balances and append events in the same transaction. Rebuild totals from events to detect drift. Record authenticated denials with a reason. Keep secrets, raw inputs and provider responses out of logs and ledger.

## Release acceptance

- **A · Contention.** Start 100 distinct authorized calls together at 25¢ against $1. With a healthy simulator, exactly four succeed, 96 hit the cap, four billable effects occur and available ends at zero. A second tenant can still spend.
- **B · Replay.** Submit 50 simultaneous copies of one request with sufficient funds. Observe one execution, one hold and one charge. A changed input under that key returns 409.
- **C · Recovery.** Stop the process after the simulator bills and before settlement. Restart, reconcile twice and verify a single charge. A missing provider answer leaves the hold intact.
- **D · Isolation.** A revoked key cannot execute or retrieve results. Another tenant cannot read a known execution ID. Reader mutations fail. Verify no provider contact on rejected calls.
- **E · Time and policy.** Race a cap reduction against admission. Both possible orderings preserve the invariant. Cross midnight UTC at month end with an open hold and verify both periods independently.
- **F · Usability.** A reviewer can start from a clean checkout, run A and explain a denial within ten minutes on a documented reference machine. Report measured setup time and prerequisites.
