# Recover a stuck hold

Use this procedure when an execution stays `held` after a timeout, lost provider response or process restart. Callcap never releases a hold because it is old. Unknown charges stay reserved until a receipt proves the outcome.

The demo provider stores independent receipts in `callcap/storage/provider.sqlite`. Lookups do not create a bill. Fault controls stay out of normal deployments.

## Check the ledger and recover abandoned work

From `callcap/` after migration:

```powershell
go run . ledger:check
go run . executions:reconcile
```

`executions:reconcile` claims a bounded batch of stale holds, looks up each receipt and settles a confirmed success or rejection. It retries dispatch only when the original execution ID is still inside the provider deduplication window. The command prints the oldest hold age, lookup failures and one outcome per claimed execution. A scheduled run does the same work every minute.

Readers cannot trigger recovery. Settlement stays on `executions:reconcile`. The admin execution page looks up the independent receipt and shows the next action; it never releases a hold.

## Look up the receipt

If a hold remains, open the execution in the admin SPA for the receipt status, or look up the execution ID from the 202 response:

```powershell
go run . provider:lookup ex_...
```

- A `succeeded` or `rejected` receipt is proof. Run `executions:reconcile` again. Repeated settlement must leave totals and the terminal ledger event unchanged.
- `missing_receipt` means the simulator has no record. If dispatch never started, or started inside the 24-hour dedup window, reconciliation may retry with the same execution ID. After that window it will not redispatch.

## Escalate when proof is unavailable

Keep the hold. Do not edit balances, delete ledger rows or invent a rejection. Record the execution ID, tenant, oldest hold age and `lookup_error` (`missing_receipt`, `lookup_failed` or `dedup_expired`). Escalate to the operator who owns the provider credential and the independent receipt store. Resume only after a lookup returns a confirmed receipt or a later provider review supplies equivalent proof.

`lookup_failed` means the receipt store could not be read. Restore lookup access, then reconcile. A missing answer is not a rejection.
