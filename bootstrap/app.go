package bootstrap

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/schedule"
	"go.laravel.com/web"

	"app/database/migrations"
	"app/internal/approvals"
	"app/internal/deployments"
	"app/internal/identity"
	platformqueue "app/internal/platform/queue"
	"app/internal/proof"
	"app/resources"
)

func Options() laravel.Options {
	queueConnections := make(map[string]queue.Connection)
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			url := env.String("GATE_NATS_URL", "")
			if url == "" {
				return
			}
			database := cfg.Queue.Connections["database"]
			if database.Driver == "database" {
				queueConnections["database"] = queue.Connection{
					Driver: platformqueue.New(database, url, env.String("GATE_NATS_SUBJECT", "gate.queue.wake")),
					Queue:  database.Queue,
				}
			}
		},
		QueueConnections: queueConnections,
		Routes:           laravel.Routes{Web: routes, Health: "/up"},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[identity.User]{})
			m.Web.Append(inertia.Middleware{
				ErrorPage:      "Error",
				EncryptHistory: strings.HasPrefix(cfg.App.URL, "https://"),
				Share: func(r *web.Request) (inertia.Props, error) {
					return inertia.Props{"user": auth.User[identity.User](r)}, nil
				},
			})
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Seeders:    []laravel.Seeder{{Name: "demo", Run: identity.SeedDemo}},
		Commands:   []laravel.Command{&deployments.ReconcileCommand{}, &proof.ControlCommand{}},
		Jobs:       []any{proof.ControlJob{}},
		Workflows:  []any{deployments.Deployment{}},
		Schedule:   func(_ context.Context, s *schedule.Schedule) { s.Command("workflow:recover").EveryMinute() },
		Ticks: []laravel.Tick{{
			Name: "reconcile-approvals", Every: 100 * time.Millisecond, Immediately: true,
			When: func(host laravel.Host) bool { return host.IsWorker() && os.Getenv("GATE_MANUAL_RELAY") != "true" },
			Run:  deployments.Reconcile,
		}},
	}
}

func routes(router *routing.Router, _ *config.Config) {
	router.Get("/", func(*web.Request) *web.Response { return web.Text("Gate — deployment approvals") })
	identity.RegisterRoutes(router)
	router.Middleware(auth.Authenticate{}).Group(func(router *routing.Router) {
		router.Post("/logout", identity.Logout)
		approvals.RegisterRoutes(router)
	})
	router.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
