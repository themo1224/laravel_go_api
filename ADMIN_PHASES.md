# Callcap admin | Shadcn SPA from clone to reviewer path

[Product requirements](PRD.md) · [API and local setup](README.md) · [Product roadmap](PHASES.md)

The browser admin is the Vite SPA in [`admin/`](admin/), cloned from [satnaing/shadcn-admin](https://github.com/satnaing/shadcn-admin). It talks to Callcap over CORS with operator Bearer tokens. Check off delivered implementation tasks; count a phase only when its exit check passes.

## 0–10% · Clone and baseline

- [x] Clone `satnaing/shadcn-admin` into `admin/`, drop the nested Git metadata, keep the MIT license.
- [x] Install with the template pnpm lockfile and confirm the Vite dev server.
- [x] Rebrand the shell to Callcap. Remove demo Users, Tasks, Chats, Apps, Help Center, and unused auth screens.
- [x] Record this checklist and the admin install notes.

**Exit** — `admin/` builds, demo pages are gone, and Callcap still runs independently.

## 10–25% · Complete the JSON admin API

- [x] Add Bearer-protected `GET /api/v1/admin/me`, `/balances`, `/executions`, and `/executions/{id}`.
- [x] Keep existing grant and limit routes. Readers can read; only admins can write.
- [x] Enable CORS for the local SPA origins. Allow `Authorization` and `Content-Type`. Do not use cookie credentials.
- [x] Cover reader reads, reader write 403, worker 401, unknown execution 404, and held receipt fields.

**Exit** — curl with the seeded admin token loads me, balances, grants, executions, and one execution detail. Reader writes still 403.

## 25–40% · Real operator auth in the SPA

- [x] Sign in with the operator token. Validate it with `GET /api/v1/admin/me`.
- [x] Send `Authorization: Bearer` from `VITE_API_URL`. Persist the token in `sessionStorage`.
- [x] Guard authenticated routes. Sign-out and 401 clear the session.

**Exit** — seeded admin and reader tokens open the shell; a worker token is rejected; refresh keeps the session for the tab.

## 40–55% · Balances dashboard and limit edits

- [x] Show tenant period cap, held, spent, and available.
- [x] Show the policy-change audit.
- [x] Admins can set a current-month limit. Readers cannot. A limit below usage shows the API error.

**Exit** — admin lowers the south cap and sees the new available amount; reader cannot edit.

## 55–70% · Grants

- [x] List agent grants for `enrich_contact`.
- [x] Admins can grant or revoke. Readers inspect only.
- [x] Refresh the audit after a change.

**Exit** — admin revokes `north-worker`; a subsequent worker call returns 403; reader cannot toggle grants.

## 70–85% · Execution ledger and charge review

- [x] Filter the paginated ledger by tenant, outcome, and execution ID.
- [x] Show tenant, decision, original price, and hold/spent movements together.
- [x] Held executions show receipt lookup and the recovery next action.

**Exit** — after a denied south call, the reviewer opens that execution and reads tenant, `budget_exceeded (denied)`, `$0.25`, and zero hold/spent without SQL.

## 85–94% · Retire Inertia admin, package, and test

- [x] Remove Inertia admin routes and pages. Keep `/up` and the JSON API.
- [x] Point the Playwright reviewer journey at the SPA.
- [x] Add CI for the admin build. Serve the built SPA beside the API in Compose.

**Exit** — Compose + seed still completes acceptance F through the SPA. Inertia admin URLs are gone.

## 94–100% · Reviewer evidence

- [x] README quickstart: start API and `admin/`, use Demo sign in, review a denial.
- [ ] License review includes the cloned MIT sources.
- [x] Link this checklist from the product README. Keep the historical Inertia notes in `PHASES.md`.

**Exit** — a reviewer can clone, seed, sign in to the SPA, and explain a charge using only the SPA and API.

