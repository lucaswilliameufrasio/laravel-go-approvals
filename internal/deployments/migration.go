package deployments

import (
	"context"

	"go.laravel.com/db"
)

func Migrate(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE simulated_deploys (
			approval_id INTEGER PRIMARY KEY REFERENCES approval_requests(id), deployed_at INTEGER NOT NULL
		);
	`)
	return err
}

func IndexWorkflowsByApproval(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE INDEX gate_workflow_approval ON workflow_runs
		(workflow, json_extract(input, '$.approval_id'), created_at)`)
	return err
}
