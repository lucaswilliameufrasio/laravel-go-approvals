package deployments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

const undelivered = `workflow_id IS NULL OR signal_pending = TRUE`

type pendingApproval struct {
	ID            int64   `json:"id"`
	WorkflowID    *string `json:"workflow_id"`
	SignalPending bool    `json:"signal_pending"`
}

func Reconcile(ctx context.Context) (failure error) {
	pending, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM approval_requests WHERE `+undelivered+`)`)
	if err != nil || !pending {
		return err
	}
	lock := cache.Lock("gate.approval.reconcile", 2*time.Minute)
	acquired, err := lock.Acquire(ctx)
	if err != nil || !acquired {
		return err
	}
	defer func() {
		release, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, err := lock.Release(release)
		failure = errors.Join(failure, err)
	}()

	rows, err := db.Select[pendingApproval](ctx, `SELECT id, workflow_id, signal_pending FROM approval_requests
		WHERE `+undelivered+` ORDER BY id LIMIT 50`)
	if err != nil {
		return err
	}
	type delivery struct {
		id        int64
		runID     string
		delivered bool
	}
	changes := make([]delivery, 0, len(rows))
	for _, row := range rows {
		runID, err := resolveRun(ctx, row)
		if err != nil {
			failure = errors.Join(failure, err)
			continue
		}
		var delivered bool
		if row.SignalPending {
			delivered, err = deliverSignal(ctx, row.ID, runID)
			failure = errors.Join(failure, err)
		}
		if row.WorkflowID == nil || delivered {
			changes = append(changes, delivery{row.ID, runID, delivered})
		}
	}
	if len(changes) > 0 {
		saved := db.Transaction(ctx, func(ctx context.Context) error {
			for _, change := range changes {
				_, err := db.Exec(ctx, `UPDATE approval_requests SET workflow_id = ?,
					signal_pending = signal_pending AND NOT ?
					WHERE id = ? AND (workflow_id IS NULL OR workflow_id = ?)`,
					change.runID, change.delivered, change.id, change.runID)
				if err != nil {
					return err
				}
			}
			return nil
		})
		failure = errors.Join(failure, saved)
	}
	return failure
}

func deliverSignal(ctx context.Context, id int64, runID string) (bool, error) {
	result, err := workflow.Resume(ctx, decisionToken(id), struct{}{})
	if err != nil {
		return false, err
	}
	if result == workflow.ResumeNotFound {
		run, found, err := workflow.Find(ctx, workflow.RunID(runID))
		if err != nil || !found || !run.Status.Ended() {
			return false, err
		}
		return true, nil
	}
	return result == workflow.ResumeDelivered, nil
}

func resolveRun(ctx context.Context, row pendingApproval) (string, error) {
	if row.WorkflowID != nil {
		return *row.WorkflowID, nil
	}
	id := row.ID
	runID, err := db.SelectOne[string](ctx, `SELECT id FROM workflow_runs
		WHERE workflow = ? AND json_extract(input, '$.approval_id') = ? ORDER BY created_at LIMIT 1`, workflowName, id)
	if db.IsNotFound(err) {
		started, startErr := workflow.ClaimToken(decisionToken(id)).
			StartOnce(ctx, fmt.Sprintf("gate.deployment.%d", id), Deployment{ApprovalID: id})
		runID, err = string(started.ID), startErr
	}
	return runID, err
}
