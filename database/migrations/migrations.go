package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/workflow"

	"app/internal/approvals"
	"app/internal/deployments"
	"app/internal/identity"
	"app/internal/proof"
)

// All are the application's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_12_03_000001_gate", Run: gate},
	{Name: "2026_12_03_000002_cache", Run: cache.CreateTables},
	{Name: "2026_12_03_000003_queue", Run: queue.CreateTables},
	{Name: "2026_12_03_000004_workflow", Run: workflow.CreateTables},
	{Name: "2026_12_03_114341_index_gate_workflows_by_approval", Run: deployments.IndexWorkflowsByApproval},
}

func gate(ctx context.Context) error {
	for _, migrate := range []func(context.Context) error{
		identity.Migrate,
		approvals.Migrate,
		deployments.Migrate,
		proof.Migrate,
	} {
		if err := migrate(ctx); err != nil {
			return err
		}
	}
	return nil
}
