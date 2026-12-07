package deployments

import (
	"context"

	"go.laravel.com/console"
)

type ReconcileCommand struct{}

func (*ReconcileCommand) Name() string        { return "gate:reconcile" }
func (*ReconcileCommand) Description() string { return "Deliver pending approval starts and decisions" }

func (*ReconcileCommand) Run(ctx context.Context, _ *console.Console) error {
	return Reconcile(ctx)
}
