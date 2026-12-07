package approvals

import (
	"context"

	"go.laravel.com/db"
)

func Migrate(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE approval_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			service TEXT NOT NULL, version TEXT NOT NULL, environment TEXT NOT NULL,
			justification TEXT NOT NULL, requester_id INTEGER NOT NULL REFERENCES users(id),
			approver_id INTEGER NOT NULL REFERENCES users(id), submission_key TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending', requested_at INTEGER NOT NULL, deadline INTEGER NOT NULL,
			workflow_id TEXT, signal_pending BOOLEAN NOT NULL DEFAULT FALSE,
			UNIQUE (requester_id, submission_key)
		);
		CREATE INDEX approval_requester ON approval_requests(requester_id, id);
		CREATE INDEX approval_approver ON approval_requests(approver_id, id);
		CREATE INDEX approval_relay ON approval_requests(id) WHERE workflow_id IS NULL OR signal_pending = TRUE;
		CREATE TABLE approval_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			approval_id INTEGER NOT NULL REFERENCES approval_requests(id), actor_id INTEGER REFERENCES users(id),
			kind TEXT NOT NULL, phase TEXT NOT NULL, occurred_at INTEGER NOT NULL,
			reason TEXT, decision_key TEXT, UNIQUE (approval_id, phase)
		);
	`)
	return err
}
