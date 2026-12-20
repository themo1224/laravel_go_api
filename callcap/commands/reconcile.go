package commands

import (
	"app/services"
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

type Reconcile struct{}

func (*Reconcile) Name() string { return "executions:reconcile" }
func (*Reconcile) Description() string {
	return "Recover stale held executions and report reconciliation outcomes"
}

func (*Reconcile) Run(ctx context.Context, c *console.Console) error {
	report, failures, err := reconcile(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("oldest_hold_age=%s claimed=%d settled=%d held=%d lookup_failures=%d",
		services.FormatHoldAge(report.OldestHold), report.Claimed, report.Settled, report.Held, failures))
	for _, outcome := range report.Outcomes {
		c.Line(outcome)
	}
	c.Line("All period balances agree with the ledger.")
	return nil
}

func reconcile(ctx context.Context) (services.ReconcileReport, int64, error) {
	report, err := services.From(ctx).Reconcile(ctx)
	if err != nil {
		return report, 0, err
	}
	failures, err := services.LookupFailures(ctx)
	if err != nil {
		return report, 0, err
	}
	return report, failures, services.CheckLedger(ctx)
}

type ProviderLookup struct{}

func (*ProviderLookup) Name() string { return "provider:lookup" }
func (*ProviderLookup) Description() string {
	return "Look up an independent provider receipt by execution ID"
}

func (*ProviderLookup) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "ID", Description: "The execution ID to look up", Required: true},
	}
}

func (*ProviderLookup) Run(ctx context.Context, c *console.Console) error {
	id := c.Args[0]
	receipt, err := services.From(ctx).Lookup(id)
	if db.IsNotFound(err) {
		c.Line("missing_receipt " + id)
		return nil
	}
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("id=%s status=%s charged_cents=%d", id, receipt.Status, receipt.ChargedCents))
	return nil
}
