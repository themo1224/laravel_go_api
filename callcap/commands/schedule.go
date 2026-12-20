package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("executions:reconcile", ReconcileScheduled).EveryMinute()
}

func ReconcileScheduled(ctx context.Context) error {
	_, _, err := reconcile(ctx)
	return err
}
