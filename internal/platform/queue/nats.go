package queue

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"go.laravel.com/config"
	"go.laravel.com/db"
	laravelqueue "go.laravel.com/queue"
)

const fallback = time.Second

// NATS keeps all jobs and leases in Laravel's database queue.
// NATS messages only tell an idle worker to check its queues again.
type NATS struct {
	database config.QueueConnection
	url      string
	subject  string
	wake     chan struct{}

	connect   sync.Once
	subscribe sync.Once
	client    *nats.Conn
}

func New(database config.QueueConnection, url, subject string) *NATS {
	return &NATS{database: database, url: url, subject: subject, wake: make(chan struct{}, 1)}
}

func (q *NATS) databaseDriver(ctx context.Context) *laravelqueue.DatabaseDriver {
	if q.database.Connection != "" {
		ctx = db.Connection(ctx, q.database.Connection)
	}
	return laravelqueue.NewDatabaseDriver(db.From(ctx), q.database.Table)
}

func (q *NATS) connection() *nats.Conn {
	q.connect.Do(func() {
		client, err := nats.Connect(
			q.url, nats.Name("Gate queue wakeup"), nats.Timeout(250*time.Millisecond),
			nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1), nats.ReconnectBufSize(-1),
		)
		if err != nil {
			slog.Warn("Gate could not initialize NATS queue notifications; using SQLite polling")
			return
		}
		q.client = client
	})
	return q.client
}

func (q *NATS) notify() {
	if client := q.connection(); client != nil {
		// A failed or lost signal leaves the durable job available for the next poll.
		_ = client.Publish(q.subject, nil)
	}
}

func (q *NATS) Push(ctx context.Context, name string, payload []byte, delay time.Duration) error {
	if err := q.databaseDriver(ctx).Push(ctx, name, payload, delay); err != nil {
		return err
	}
	if delay <= 0 {
		q.notify()
	}
	return nil
}

func (q *NATS) PushBulk(ctx context.Context, name string, payloads [][]byte) error {
	err := q.databaseDriver(ctx).PushBulk(ctx, name, payloads)
	if len(payloads) > 0 {
		q.notify()
	}
	return err
}

func (q *NATS) Reserve(ctx context.Context, names []string) (laravelqueue.Reserved, error) {
	q.subscribe.Do(func() {
		if client := q.connection(); client != nil {
			subscription, err := client.Subscribe(q.subject, func(_ *nats.Msg) {
				select {
				case q.wake <- struct{}{}:
				default:
				}
			})
			if err != nil {
				slog.Warn("Gate could not subscribe to NATS queue notifications; using SQLite polling")
				return
			}
			_ = subscription.SetPendingLimits(64, 4096)
		}
	})
	driver := q.databaseDriver(ctx)
	job, err := driver.Reserve(ctx, names)
	if job != nil || err != nil {
		return job, err
	}

	timer := time.NewTimer(fallback)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-q.wake:
	case <-timer.C:
	}
	return driver.Reserve(ctx, names)
}

func (q *NATS) Clear(ctx context.Context, name string) (int64, error) {
	return q.databaseDriver(ctx).Clear(ctx, name)
}

func (q *NATS) Sizes(ctx context.Context, name string) (laravelqueue.Sizes, error) {
	return q.databaseDriver(ctx).Sizes(ctx, name)
}

func (q *NATS) Close() error {
	q.connect.Do(func() {})
	if q.client != nil {
		q.client.Close()
	}
	return nil
}
