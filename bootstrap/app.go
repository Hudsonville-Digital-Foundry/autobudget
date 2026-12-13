package bootstrap

import (
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"autobudget/actions"
	"autobudget/commands"
	"autobudget/database/migrations"
	"autobudget/database/schema"
	"autobudget/database/seeders"
	"autobudget/live"
	"autobudget/mailers"
	"autobudget/mcp"
	"autobudget/models"
	"autobudget/resources"
	"autobudget/routes"
	"autobudget/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Append(web.MiddlewareFunc(secureHeaders))
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Errors: web.Errors{Render: renderError},

		Views: resources.Views,

		// SQLite comes first: a self-hosted Autobudget is one container and one database file.
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Services:  laravel.BuildServices(services.New),
		Listeners: []laravel.Listener{laravel.Listen(live.Store)},

		Commands: commands.All,
		Schedule: commands.Schedule,
		// A self-hosted Autobudget is one process, so payday emails, bank sync, Claude's suggestions, and
		// archiving finished plans run from the server itself.
		Ticks: []laravel.Tick{{
			Name:   "payday-emails",
			Every:  10 * time.Minute,
			Jitter: time.Minute,
			When:   func(host laravel.Host) bool { return host.IsServer() },
			Run:    commands.SendPaydayEmails,
		}, {
			Name:   "bank-sync",
			Every:  30 * time.Minute,
			Jitter: 10 * time.Minute,
			When:   func(host laravel.Host) bool { return host.IsServer() },
			Run:    commands.SyncDueBanks,
		}, {
			Name:   "claude-suggestions",
			Every:  30 * time.Minute,
			Jitter: 10 * time.Minute,
			When:   func(host laravel.Host) bool { return host.IsServer() },
			Run:    actions.SuggestEverywhere,
		}, {
			Name:   "rate-refresh",
			Every:  6 * time.Hour,
			Jitter: 30 * time.Minute,
			When:   func(host laravel.Host) bool { return host.IsServer() },
			Run:    commands.RefreshDueRates,
		}, {
			Name:   "end-plans",
			Every:  6 * time.Hour,
			Jitter: 30 * time.Minute,
			When:   func(host laravel.Host) bool { return host.IsServer() },
			Run:    commands.ArchiveEndedPlans,
		}, {
			Name:  "live-prune",
			Every: time.Hour,
			When:  func(host laravel.Host) bool { return host.IsServer() },
			Run:   live.Prune,
		}},
		// The first Autobudget's database, read once by import:old-app.
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Database.Connections = map[string]config.Connection{"old-app": {URL: env.String("OLD_APP_DATABASE_URL", "")}}
		},
		Packages: []laravel.Package{trustedProxies{}, mcp.New(), mailers.Package{}},
	}
}

// trustedProxies trusts the X-Forwarded-* headers of the proxies TRUSTED_PROXIES lists, as
// comma-separated addresses or networks such as 10.0.0.0/8. Behind a TLS-terminating proxy,
// generated URLs (such as the MCP OAuth metadata) need the forwarded scheme and host.
type trustedProxies struct{}

func (trustedProxies) Register(app *laravel.Registrar) error {
	var proxies []string
	for _, proxy := range strings.Split(app.Env().String("TRUSTED_PROXIES", ""), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}

	if len(proxies) > 0 {
		app.Middleware(func(m *laravel.Middleware) {
			m.Proxies = proxies
		})
	}

	return nil
}
