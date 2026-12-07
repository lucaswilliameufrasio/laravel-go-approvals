package identity

import (
	"context"
	"errors"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

var errDemoOnly = errors.New("the demo seeder requires APP_ENV=local")

func SeedDemo(ctx context.Context) error {
	if config.From(ctx).App.Env != "local" {
		return errDemoOnly
	}
	password, err := hash.Make(ctx, "gate-demo-2026")
	if err != nil {
		return err
	}
	for _, user := range []User{
		{Name: "Alice Lima", Email: "alice@gate.test", Role: "requester"},
		{Name: "Bruno Alves", Email: "bruno@gate.test", Role: "approver"},
	} {
		_, err := db.Exec(ctx, `INSERT INTO users (name, email, role, password, created_at, updated_at)
			VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) ON CONFLICT(email) DO NOTHING`,
			user.Name, user.Email, user.Role, password)
		if err != nil {
			return err
		}
	}
	return nil
}
