# Commands

The service binary is its own console: `./app <command>`, `go run . <command>`, or
`gok <command>` from anywhere inside the service. With no command it serves HTTP.

| Built in | |
|---|---|
| `serve` | HTTP server with graceful shutdown on SIGINT/SIGTERM |
| `migrate`, `migrate:rollback`, `migrate:reset`, `migrate:fresh`, `migrate:status` | see [migrations](05-migrations.md) |
| `db:seed [--class=Name]` | run seeders |
| `route:list` | every route |
| `key:generate [--show]` | new `APP_KEY` written to `.env` |
| `list` | everything, including your commands |
| `--version` | the gok version the service was built with |

## Your own

```bash
gok make:command report:send --description="Email yesterday's report"
```

```go
var reportSendCommand = gok.CommandFunc("report:send", "Email yesterday's report",
	func(ctx context.Context, app *gok.App, args []string) error {
		// ctx carries the database: call actions or the orm as in a request
		return nil
	})
```

For flags, use `flag.NewFlagSet` on `args`. Schedule commands with cron, a
Kubernetes CronJob, or your platform's scheduler (`./app report:send`).
