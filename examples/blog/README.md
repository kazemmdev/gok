# blog

A JSON API service built with [gok](https://github.com/kazemmdev/gok).

## Run it

```bash
gok migrate          # or: go run . migrate
gok serve            # or: go run .   -> http://localhost:8080/up
```

## Add a feature

```bash
gok make:module Post title:string body:text:nullable published_at:timestamp:nullable
gok migrate
```

That creates `modules/post/` (model, dto, actions, errors, handler, module, test),
a migration, and registers both. Routes: `GET/POST /api/v1/posts`,
`GET/PUT/PATCH/DELETE /api/v1/posts/{id}`.

## Layout

```
main.go                  gok.Run(bootstrap.App())
bootstrap/app.go         the one wiring point: drivers, modules, migrations, seeders, commands
modules/<name>/          one feature: model, dto, actions (logic), errors, handler (thin), module
database/migrations/     schema history, one file per change
database/seeders/        sample and initial data
commands/                your console commands
shared/                  code two or more modules use
```

## Commands

`gok list` shows them all: `migrate`, `migrate:rollback`, `migrate:fresh --seed`,
`migrate:status`, `db:seed`, `route:list`, `key:generate`, and the `make:*` generators.
