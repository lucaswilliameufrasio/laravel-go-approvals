package approvals

import (
	"context"
	"database/sql"

	"go.laravel.com/db"
)

type Facts struct {
	Requester      string
	Approver       string
	DeployedAt     *int64
	WorkflowStatus *string
}

func Submit(ctx context.Context, requester int64, f *Submission) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		id, err := db.SelectOne[int64](ctx, `INSERT INTO approval_requests
			(requester_id, approver_id, submission_key, service, version, environment, justification, requested_at, deadline)
			SELECT ?, id, ?, ?, ?, ?, ?, unixepoch(), unixepoch() + 86400
			FROM users WHERE role = 'approver' AND id <> ? ORDER BY id LIMIT 1
			ON CONFLICT (requester_id, submission_key) DO NOTHING RETURNING id`,
			requester, f.Key, f.Service, f.Version, f.Environment, f.Justification, requester)
		if db.IsNotFound(err) {
			return db.SelectOne[int64](ctx, `SELECT id FROM approval_requests WHERE requester_id = ? AND submission_key = ?`, requester, f.Key)
		}
		if err != nil {
			return 0, err
		}
		_, err = db.Exec(ctx, `INSERT INTO approval_events (approval_id, actor_id, kind, phase, occurred_at)
			SELECT id, requester_id, 'created', 'creation', requested_at FROM approval_requests WHERE id = ?`, id)
		return id, err
	})
}

func RecordDecision(ctx context.Context, id, actor int64, f *Decision) (bool, error) {
	var reason *string
	if f.Reason != "" {
		reason = &f.Reason
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		changed, err := affected(db.Exec(ctx, `UPDATE approval_requests SET status = ?, signal_pending = TRUE
			WHERE id = ? AND status = 'pending' AND deadline > unixepoch()
			AND approver_id = ? AND requester_id <> ?
			AND EXISTS (SELECT 1 FROM users WHERE id = ? AND role = 'approver')`, f.Outcome, id, actor, actor, actor))
		if err != nil {
			return false, err
		}
		if changed {
			return true, recordFinal(ctx, id, &actor, f.Outcome, reason, &f.Key)
		}
		if err := Expire(ctx, id); err != nil {
			return false, err
		}
		event, err := db.SelectOne[Event](ctx, `SELECT id, actor_id, kind, occurred_at, reason, decision_key
			FROM approval_events WHERE approval_id = ? AND phase = 'final'`, id)
		if db.IsNotFound(err) {
			return false, nil
		}
		return event.ActorID != nil && *event.ActorID == actor && event.Kind == f.Outcome &&
			sameReason(event.Reason, reason) && event.DecisionKey != nil && *event.DecisionKey == f.Key, err
	})
}

func Expire(ctx context.Context, id int64) error {
	changed, err := affected(db.Exec(ctx, `UPDATE approval_requests SET status = ?, signal_pending = TRUE
		WHERE id = ? AND status = 'pending' AND deadline <= unixepoch()`, StatusExpired, id))
	if err != nil || !changed {
		return err
	}
	return recordFinal(ctx, id, nil, StatusExpired, nil, nil)
}

func List(ctx context.Context, userID int64, status *string, before *int64) ([]Approval, *int64, error) {
	sql := `SELECT ` + columns + ` FROM approval_requests WHERE (requester_id = ? OR approver_id = ?)`
	args := []any{userID, userID}
	if status != nil {
		sql += ` AND status = ?`
		args = append(args, *status)
	}
	if before != nil {
		sql += ` AND id < ?`
		args = append(args, *before)
	}
	items, err := db.Select[Approval](ctx, sql+` ORDER BY id DESC LIMIT 21`, args...)
	if err != nil {
		return nil, nil, err
	}
	var next *int64
	if len(items) > 20 {
		items = items[:20]
		next = &items[19].ID
	}
	if items == nil {
		items = []Approval{}
	}
	return items, next, nil
}

func Visible(ctx context.Context, id, userID int64) (Approval, error) {
	return db.SelectOne[Approval](ctx, `SELECT `+columns+
		` FROM approval_requests WHERE id = ? AND (requester_id = ? OR approver_id = ?)`, id, userID, userID)
}

func HasOtherApprover(ctx context.Context, userID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE role = 'approver' AND id <> ?)`, userID)
}

func FactsFor(ctx context.Context, id int64) (Facts, error) {
	return db.SelectOne[Facts](ctx, `SELECT requester.name AS requester, approver.name AS approver,
		deployed_at, workflow_runs.status AS workflow_status
		FROM approval_requests a JOIN users requester ON requester.id=a.requester_id
		JOIN users approver ON approver.id=a.approver_id
		LEFT JOIN simulated_deploys d ON d.approval_id=a.id
		LEFT JOIN workflow_runs ON workflow_runs.id=a.workflow_id WHERE a.id=?`, id)
}

func EventsFor(ctx context.Context, id int64) ([]Event, error) {
	return db.Select[Event](ctx, `SELECT id, actor_id, kind, occurred_at, reason, decision_key
		FROM approval_events WHERE approval_id=? ORDER BY id`, id)
}

func recordFinal(ctx context.Context, id int64, actor *int64, outcome string, reason, key *string) error {
	_, err := db.Exec(ctx, `INSERT INTO approval_events (approval_id, actor_id, kind, phase, occurred_at, reason, decision_key)
		VALUES (?, ?, ?, 'final', unixepoch(), ?, ?)`, id, actor, outcome, reason, key)
	return err
}

func sameReason(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func affected(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}
