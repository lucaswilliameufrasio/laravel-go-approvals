package proof

import (
	"context"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/queue"
)

type ControlCommand struct{}

func (*ControlCommand) Name() string        { return "gate:proof-control" }
func (*ControlCommand) Description() string { return "Enqueue the independent test job" }

func (*ControlCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "id", Required: true}}
}

func (*ControlCommand) Run(ctx context.Context, c *console.Console) error {
	id, err := strconv.ParseInt(c.Args[0], 10, 64)
	if err != nil {
		return err
	}
	_, err = queue.Dispatch(ctx, ControlJob{ID: id})
	return err
}
