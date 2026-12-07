package proof

import (
	"context"

	"go.laravel.com/db"
)

func Migrate(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `CREATE TABLE proof_checks (id INTEGER PRIMARY KEY);`)
	return err
}
