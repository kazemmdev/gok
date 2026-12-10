# Modules and generators

## make:module: the main command

```bash
gok make:module Product category_id:foreign name:string price:decimal=10,2 stock:int:default=0
```

writes `modules/product/{model,dto,errors,actions,handler,module}.go`, a test and a
migration, then registers the module and the migration. Routes:

```
GET    /api/v1/products            Index   (?page, ?per_page, ?search)
POST   /api/v1/products            Store   201
GET    /api/v1/products/{id}       Show    (id = the uuid)
PUT    /api/v1/products/{id}       Update  (PATCH too)
DELETE /api/v1/products/{id}       Destroy
```

## Fields

`name:type[=arg][:modifier...]`

| Type | Go | Column | Note |
|---|---|---|---|
| `string[=len]` | `string` | varchar(255 or len) | `required,max=len` |
| `text` | `string` | text | |
| `int`, `bigint` | `int`, `int64` | int, bigint | |
| `bool` | `bool` | tinyint(1) | |
| `decimal[=p,s]`, `float` | `float64` | decimal(10,2), double | |
| `timestamp`, `date` | `time.Time` | datetime, date | RFC 3339 in JSON |
| `json` | `json.RawMessage` | json / text | always nullable |
| `uuid` | `string` | char(36) | `uuid` rule |
| `foreign[=table]` | `int64` | bigint + foreign key | name must end in `_id` |

| Modifier | Effect |
|---|---|
| `nullable` | pointer type, NULL allowed, not required, `NullOnDelete` for foreign keys |
| `unique`, `index` | adds an index |
| `default=value` | column default. The input field becomes optional and the default fills new rows |

## The other generators

| Command | Writes |
|---|---|
| `make:model Post [fields] -m -d -a -c -t` / `--all` | pick parts: migration, dto, actions + errors, handler + module, test |
| `make:migration <name> [fields]` | a migration (see [migrations](05-migrations.md)) |
| `make:action Post Publish` | `modules/post/actions_publish.go` → `PublishPost(ctx, id)` |
| `make:command report:send --description=...` | `commands/report_send.go`, registered |
| `make:seeder Post` | `database/seeders/post_seeder.go`, registered |
| `make:middleware RequireAdmin` | `shared/middleware/require_admin.go` |
| `make:auth` | `modules/user` and its migration: register, login, me ([auth](14-auth.md)) |

All of them take `--force` to overwrite and `--db=<connection>` where it applies.
They never write half a module: if one file exists, nothing is written.

## Your own templates

`gok stub:publish` copies the templates into `stubs/`. Edit them, and the
generators use your version. The data each stub receives is in the stub itself.
