package commands

import (
	"app/services"
	"context"
	"go.laravel.com/console"
)

type Ledger struct{}

func (*Ledger) Name() string        { return "ledger:check" }
func (*Ledger) Description() string { return "Compare period balances with ledger deltas" }
func (*Ledger) Run(ctx context.Context, c *console.Console) error {
	if err := services.CheckLedger(ctx); err != nil {
		return err
	}
	c.Line("All period balances agree with the ledger.")
	return nil
}
