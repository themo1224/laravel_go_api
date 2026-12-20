package migrations

import (
	"context"
	"go.laravel.com/db"
)

func addDispatchState(ctx context.Context) error {
	for _, q := range []string{
		"ALTER TABLE executions ADD COLUMN dispatch_started_at TIMESTAMP",
		"ALTER TABLE executions ADD COLUMN claimed_until TIMESTAMP",
		"ALTER TABLE executions ADD COLUMN lookup_error TEXT",
		"ALTER TABLE executions ADD COLUMN reconciled_at TIMESTAMP",
		"CREATE INDEX executions_recovery ON executions(status, created_at)",
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
