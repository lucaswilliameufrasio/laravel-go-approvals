package identity

import (
	"context"

	"go.laravel.com/db"
)

func Migrate(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL, email TEXT NOT NULL UNIQUE, role TEXT NOT NULL,
			password TEXT NOT NULL, remember_token TEXT,
			created_at TIMESTAMP NOT NULL, updated_at TIMESTAMP NOT NULL
		);
	`)
	return err
}
