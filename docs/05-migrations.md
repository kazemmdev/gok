# Migrations

A migration is Go code with `Up` and `Down`, compiled into the binary, so a deploy
needs nothing but the binary.

```bash
gok make:migration create_tags_table name:string:unique      # creates a table
gok make:migration add_slug_to_posts_table slug:string:nullable   # alters one
gok make:migration backfill_slugs                              # blank Up/Down
```

The generator infers the body from the name, writes
`database/migrations/<timestamp>_<name>.go` and adds it to `migrations.All`.

```go
var createTagsTable = migrate.Migration{
	Name: "2026_12_11_093000_create_tags_table",
	Up: func(ctx context.Context) error {
		return schema.Create(ctx, "tags", func(t *schema.Blueprint) {
			t.ID()
			t.UUID("uuid").Unique()
			t.String("name").Unique()
			t.Timestamps()
		})
	},
	Down: func(ctx context.Context) error { return schema.DropIfExists(ctx, "tags") },
}
```

## Blueprint

| Columns | Modifiers | Table commands |
|---|---|---|
| `ID`, `UUID`, `String(n, len)`, `Text`, `LongText`, `Integer`, `BigInteger`, `Boolean`, `Decimal(n, p, s)`, `Float`, `Date`, `Timestamp`, `JSON`, `Timestamps()`, `ForeignID` | `Nullable`, `Unique`, `Index`, `Default(v)`, `Unsigned`, `Constrained(table)`, `CascadeOnDelete`, `NullOnDelete`, `RestrictOnDelete` | `Index(cols...)`, `Unique(cols...)`, `DropIndex`, `DropColumn`, `RenameColumn` |

Other helpers: `schema.Drop`, `DropIfExists`, `Rename`, `HasTable`, and `Exec` for raw SQL.

## Commands

| Command | Does |
|---|---|
| `gok migrate [--seed]` | run pending migrations as a new batch |
| `gok migrate:rollback [--step=N]` | undo the last N batches |
| `gok migrate:reset` | undo everything |
| `gok migrate:fresh [--seed]` | drop every table, migrate again |
| `gok migrate:status` | which ran, in which batch |

All of them take `--database=<name>`. In production, `reset` and `fresh` need `--force`.

## Rules

- Never edit a migration that may have run somewhere. Write a new one.
- `Down` must undo exactly what `Up` did.
- On SQLite and Postgres each migration runs in a transaction. On MySQL and MariaDB it does not.
