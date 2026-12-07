package proof

import (
	"context"

	"go.laravel.com/db"
)

type ControlJob struct {
	ID int64 `json:"id"`
}

func (ControlJob) JobName() string {
	// Keep the name used by jobs enqueued before moving this type out of main.
	return "main.controlJob"
}

func (j ControlJob) Handle(ctx context.Context) error {
	_, err := db.Exec(ctx, `INSERT INTO proof_checks (id) VALUES (?) ON CONFLICT DO NOTHING`, j.ID)
	return err
}
