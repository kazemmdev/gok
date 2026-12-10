# Structure of a service

```
main.go                  gok.Run(bootstrap.App())
bootstrap/app.go         the only wiring point
config/database.go       database connections, like Laravel's config/database.php
modules/                 one folder per feature + modules.go (modules.All)
database/migrations/     one file per schema change + migrations.go (migrations.All)
database/seeders/        seeders.All
commands/                your console commands (commands.All)
shared/                  code used by two or more modules
.env / .env.example      configuration
```

## The wiring point

```go
func App() gok.Options {
	return gok.Options{
		Drivers:    []db.Driver{sqlite.Driver, pgsql.Driver},
		Database:   config.Database, // config/database.go
		Modules:    modules.All,
		Migrations: migrations.All,
		Seeders:    seeders.All,
		Commands:   commands.All,
	}
}
```

Nothing is discovered by magic. Everything the service runs is in a Go list, so the
compiler checks it. The generators add to the lists for you.

## A module

A module is one feature, as one Go package, with **one small file per role**:

| File | Role | May use |
|---|---|---|
| `model.go` | the table row (`orm.Model` + fields) | `orm` |
| `dto.go` | `Input` (request + `validate` tags), `Resource` (response) | — |
| `actions.go` | business logic: one function per use case | `orm`, `apperr`, other modules' actions |
| `errors.go` | the `apperr` values the module returns | `apperr` |
| `handler.go` | HTTP: bind → one action → respond | `web`, its actions |
| `module.go` | `gok.Module` + its routes and middleware | `web` |
| `<name>_test.go` | feature tests | `goktest` |

The point is to keep each file short and each layer simple. When `actions.go`
grows, split it by use case (`actions_publish.go`) with `gok make:action`.
