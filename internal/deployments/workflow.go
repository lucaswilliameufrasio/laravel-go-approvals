package deployments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/workflow"

	"app/internal/approvals"
)

const workflowName = "gate.deployment.v1"

type Deployment struct {
	ApprovalID int64 `json:"approval_id"`
}

func (Deployment) WorkflowName() string { return workflowName }

func (d Deployment) Handle(run *workflow.Run) (string, error) {
	id := d.ApprovalID
	remaining, err := run.Step("load approval deadline", func(ctx context.Context) (int64, error) {
		return db.SelectOne[int64](ctx, `SELECT CASE WHEN status = 'pending' THEN max(0, deadline - unixepoch()) ELSE 0 END
			FROM approval_requests WHERE id = ?`, id)
	})
	if err != nil {
		return "", err
	}
	if remaining > 0 {
		if _, _, err := run.WaitWithin(decisionToken(id), time.Duration(remaining)*time.Second); err != nil {
			return "", err
		}
	}
	outcome, err := run.Step("read durable outcome", func(ctx context.Context) (string, error) {
		return db.TransactionValue(ctx, func(ctx context.Context) (string, error) {
			if err := approvals.Expire(ctx, id); err != nil {
				return "", err
			}
			status, err := db.SelectOne[string](ctx, `SELECT status FROM approval_requests WHERE id = ?`, id)
			if status == "pending" {
				return "", errors.New("approval has no durable outcome yet")
			}
			return status, err
		})
	})
	if err != nil || outcome != approvals.StatusApproved {
		return outcome, err
	}
	err = run.Do("persist simulated deployment", func(ctx context.Context) error {
		_, err := db.Exec(ctx, `INSERT INTO simulated_deploys (approval_id, deployed_at)
			VALUES (?, unixepoch()) ON CONFLICT (approval_id) DO NOTHING`, id)
		return err
	})
	return outcome, err
}

func decisionToken(id int64) workflow.Token[struct{}] {
	return workflow.Token[struct{}](fmt.Sprintf("gate.deployment.%d.decision", id))
}
