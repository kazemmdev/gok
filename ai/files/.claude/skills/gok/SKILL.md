---
name: gok
description: How to build in this gok service — generators, module layout, orm queries, migrations, errors and responses. Use before adding a module, endpoint, action, migration, command or seeder, or when unsure which gok API to call.
---

# Building with gok

Tests come first: write `modules/<name>/<name>_test.go` and see it fail, then
generate the rest without overwriting it (`-m -c`, below). `docs/agents/testing.md`.

Always start from a generator, then edit the generated files. Generators also
register what they create (`modules.All`, `migrations.All`, `seeders.All`,
`commands.All`).

| Need | Command |
|---|---|
| A new resource with CRUD | `gok make:module Post title:string body:text:nullable` |
| A model only, pick parts | `gok make:model Post title:string -m -d -a -c -t` |
| A new resource whose tests you wrote first | `gok make:model Post title:string -m -c` (everything but the test) |
| A column on an existing table | `gok make:migration add_slug_to_posts_table slug:string:nullable:unique` |
| A use case beyond CRUD | `gok make:action Post Publish` → `modules/post/actions_publish.go` |
| A console command | `gok make:command report:send --description="..."` |
| Seed data | `gok make:seeder Post` |
| Middleware | `gok make:middleware RequireAdmin` → `shared/middleware/` |
| Users and login (if `modules/user` is missing) | `gok make:auth` |
| Change what generators write | `gok stub:publish`, then edit `stubs/*.tmpl` |

Fields are `name:type[:modifier...]`.
- Types: `string[=len]`, `text`, `int`, `bigint`, `bool`, `decimal[=p,s]`, `float`, `timestamp`, `date`, `json`, `uuid`, `foreign[=table]`.
- Modifiers: `nullable`, `unique`, `index`, `default=value`.
- Use `--db=<connection>` to put a module on another database. Connections live in `config/database.go`; add one there (with its driver in `Drivers`) before using it.

After adding an action, wire it in the handler and route:

```go
// module.go
func Routes(r *web.Router) {
	r.Resource("posts", Handler{})
	r.Post("/posts/{id}/publish", Handler{}.Publish)
}
```

## The orm

```go
orm.Find[Post](ctx, id)                       // by integer id
orm.FindBy[Post](ctx, "uuid", uuid)           // ErrNotFound -> 404 automatically
orm.Query[Post](ctx).Where("status", "draft").Where("views", ">", 10).
    WhereIn("id", ids).WhereNull("deleted_at").Search(q, "title", "body").
    OrderBy("title").Latest().Limit(10).Get() // also First, Count, Exists, Paginate(page, per)
orm.Query[Post](ctx).Where("user_id", uid).Update(map[string]any{"status": "archived"})
orm.Create(ctx, &post); orm.Save(ctx, &post); orm.Delete(ctx, &post)
orm.Transaction(ctx, func(ctx context.Context) error { ... })   // pass the inner ctx on
orm.On(ctx, "reporting")                      // another connection for one call
```

## Errors and responses

- In an action, return `apperr.NotFound/Forbidden/Conflict/BadRequest(...)` or a module error from
  `errors.go`. A validation failure is `apperr.Validation(map[string]string{"field": "message"})` (422).
- In a handler, use `c.Bind(&in)` (JSON + validate → 400/422), then `c.Success(v)`, `c.Created(v)` or `c.Message("...")`.
  Return errors; never write them.

## Authentication

`auth.Required()` (package `gok/auth`) is the middleware for logged-in users: on a module
(`Middleware: []web.Middleware{auth.Required()}`) or one route. In an action, `auth.ID(ctx)` is
the caller's `users.uuid`. Don't import `modules/user` for that. In tests: `app.ActingAs(uuid)`.

## Migrations

`schema.Create/Alter/DropIfExists/Rename/Exec` inside `Up` and `Down`. Columns:
- `t.ID()`, `t.UUID`, `t.String(n, len)`, `t.Text`, `t.Integer`, `t.BigInteger`, `t.Boolean`
- `t.Decimal(n, p, s)`, `t.Float`, `t.Date`, `t.Timestamp`, `t.JSON`, `t.Timestamps()`
- `t.ForeignID("user_id").Constrained().CascadeOnDelete()`

Chain `.Nullable() .Unique() .Index() .Default(v)` on a column. On a table: `t.Index(cols...)`, `t.DropColumn`, `t.RenameColumn`.

On MySQL and MariaDB, DDL is not transactional, so keep one change per migration.

## Tests

```go
app := goktest.New(t, bootstrap.App())                 // in-memory SQLite, migrated
app.Post("/api/v1/posts", map[string]any{...}).AssertStatus(201).Payload()
app.Headers["X-API-Key"] = "k"; app.Ctx()              // ctx for calling actions directly
```

Full docs: `$(go env GOMODCACHE)/github.com/kazemmdev/gok@<version>/docs/`.
