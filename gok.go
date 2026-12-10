// Package gok is a small Laravel-style framework for JSON API microservices.
//
// A service has one wiring point, bootstrap/app.go, that returns Options:
//
//	func App() gok.Options {
//		return gok.Options{
//			Drivers:    []db.Driver{sqlite.Driver, mysql.Driver},
//			Database:   config.Database,
//			Modules:    modules.All,
//			Migrations: migrations.All,
//		}
//	}
//
// and main.go calls gok.Run(bootstrap.App()). The same binary serves HTTP
// (the default) and runs commands: ./app migrate, ./app route:list, ...
package gok

import (
	"context"
	"net/http"
	"os"

	"github.com/kazemmdev/gok/config"
	"github.com/kazemmdev/gok/db"
	"github.com/kazemmdev/gok/migrate"
	"github.com/kazemmdev/gok/web"
)

// Version is the framework version.
const Version = "0.1.0"

// Options is everything a service registers. Every list is explicit Go, so
// the compiler checks the wiring; the generators keep the lists up to date.
type Options struct {
	Drivers    []db.Driver              // database drivers compiled in (sqlite.Driver, mysql.Driver, mysql.MariaDB, pgsql.Driver)
	Database   func(env *Env) db.Config // the service's config/database.go; nil uses config.Database
	Modules    []Module                 // feature modules; their routes mount under the API prefix
	Migrations []migrate.Migration      // database/migrations.All
	Seeders    []Seeder                 // database/seeders.All
	Commands   []Command                // your own console commands
	Middleware []web.Middleware         // applied to every module route
	Routes     func(r *web.Router)      // extra routes under the API prefix
	Configure  func(cfg *config.Config) // change config in code after .env is read
}

// Env is the merged .env and process environment, as config files read it.
type Env = config.Env

// Module is one feature: its routes and the middleware they need.
type Module struct {
	Name       string
	Routes     func(r *web.Router)
	Middleware []web.Middleware
}

// Seeder fills the database with data.
type Seeder struct {
	Name string
	Run  func(ctx context.Context) error
}

// App is a running service.
type App struct {
	Config  *config.Config
	DB      *db.Manager
	Router  *web.Router
	Options Options
	Dir     string // working directory .env was read from
}

// New loads config from dir (".env" and the environment) and opens the databases.
func New(opts Options, dir string) (*App, error) {
	env, err := config.ReadEnv(dir)
	if err != nil {
		return nil, err
	}
	return NewWithConfig(opts, config.FromEnv(env))
}

// NewWithConfig builds an app from an already-read config (used by tests).
// Options.Database and then Options.Configure are applied to it first.
func NewWithConfig(opts Options, cfg *config.Config) (*App, error) {
	if opts.Database != nil && cfg.Env != nil {
		cfg.DB = opts.Database(cfg.Env)
	}
	if cfg.Env != nil {
		if err := cfg.Env.Err(); err != nil {
			return nil, err
		}
	}
	if opts.Configure != nil {
		opts.Configure(cfg)
	}
	manager, err := db.NewManager(opts.Drivers, cfg.DB)
	if err != nil {
		return nil, err
	}
	web.Debug = cfg.App.Debug
	a := &App{Config: cfg, DB: manager, Options: opts, Dir: "."}
	a.Router = a.buildRouter()
	return a, nil
}

// Context returns ctx with the database manager and config attached, for code
// that runs outside a request (commands, seeders, tests).
func (a *App) Context(ctx context.Context) context.Context {
	return db.WithManager(config.With(ctx, a.Config), a.DB)
}

// Handler is the full HTTP handler: global middleware around the router.
func (a *App) Handler() http.Handler {
	var h http.Handler = a.Router
	h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.Router.ServeHTTP(w, r.WithContext(a.Context(r.Context())))
	})
	h = web.CORS(a.Config.HTTP.CORSOrigins)(h)
	h = web.Logger(h)
	return web.Recover(h)
}

// Migrator returns a migrator over the registered migrations.
func (a *App) Migrator() *migrate.Migrator {
	return &migrate.Migrator{DB: a.DB, Migrations: a.Options.Migrations, Out: os.Stdout}
}

// Close releases the database connections.
func (a *App) Close() error { return a.DB.Close() }

func (a *App) buildRouter() *web.Router {
	r := web.NewRouter()
	r.Get("/up", func(c *web.Ctx) error { return c.Success(map[string]string{"status": "ok"}) })
	r.Group(a.Config.HTTP.Prefix, func(api *web.Router) {
		api.Use(a.Options.Middleware...)
		for _, m := range a.Options.Modules {
			if m.Routes != nil {
				api.Group("/", m.Routes, m.Middleware...)
			}
		}
		if a.Options.Routes != nil {
			a.Options.Routes(api)
		}
	})
	return r
}
