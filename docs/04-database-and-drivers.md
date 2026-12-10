# Databases and drivers

Database config works like Laravel's `config/database.php`. A **connection** has a
name and a **driver**, plus host, port, database, username and password. A
service lists its connections in `config/database.go`, and `DB_CONNECTION` picks
the default one:

```dotenv
DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=blog
DB_USERNAME=blog
DB_PASSWORD=secret
# DB_URL=mysql://blog:secret@127.0.0.1:3306/blog   overrides the values above
```

```go
// config/database.go (written by gok new)
func Database(env *gok.Env) db.Config {
	url := env.String("DB_URL", "")
	return db.Config{
		Default: strings.ToLower(env.String("DB_CONNECTION", "sqlite")),
		Connections: map[string]db.ConnConfig{
			"sqlite":  {Driver: "sqlite", URL: url, Database: env.String("DB_DATABASE", "storage/app.db")},
			"mysql":   {Driver: "mysql", URL: url, Host: env.String("DB_HOST", "127.0.0.1"), Port: env.Int("DB_PORT", 3306), ...},
			"mariadb": {Driver: "mariadb", ...},
			"pgsql":   {Driver: "pgsql", ..., Options: map[string]string{"sslmode": env.String("DB_SSLMODE", "prefer")}},
		},
	}
}
```

`bootstrap/app.go` passes it in with `Database: config.Database`. Without it, gok
uses the same defaults (`config.Database` in the framework).

## Drivers

| Driver | `Drivers` entry | Package | Notes |
|---|---|---|---|
| `sqlite` | `sqlite.Driver` | `gok/db/sqlite` | pure Go, no cgo. `Database` is a file path or `:memory:` |
| `mysql` | `mysql.Driver` | `gok/db/mysql` | |
| `mariadb` | `mysql.MariaDB` | `gok/db/mysql` | same protocol and grammar as MySQL |
| `pgsql` | `pgsql.Driver` | `gok/db/pgsql` | PostgreSQL through pgx |

Only drivers listed in `Drivers` in `bootstrap/app.go` are compiled in, so a
SQLite service does not carry the Postgres client. `gok new --db=pgsql` lists the
one you chose. To switch, add the driver to `Drivers` and change `DB_CONNECTION`.
Using a connection whose driver is not listed is an error that names the missing entry.

## `ConnConfig` fields

| Field | Laravel key | Used by |
|---|---|---|
| `Driver` | `driver` | all |
| `URL` | `url` | all; its parts override the fields below |
| `Host`, `Port` | `host`, `port` | mysql, mariadb, pgsql |
| `Database` | `database` | all (the file path for sqlite) |
| `Username`, `Password` | `username`, `password` | mysql, mariadb, pgsql |
| `Charset`, `Collation` | `charset`, `collation` | mysql, mariadb (`Charset` also for pgsql) |
| `Options` | `sslmode`, `options` | extra driver parameters: `sslmode`, `search_path` (pgsql), `tls`, `timeout` (mysql) |

Connections are opened the first time they are used. The default connection is
opened at startup, so a bad driver name fails at boot.

## Several connections

Add an entry with its own env keys:

```go
"reporting": {
	Driver:   "pgsql",
	URL:      env.String("DB_REPORTING_URL", ""),
	Host:     env.String("DB_REPORTING_HOST", "127.0.0.1"),
	Port:     env.Int("DB_REPORTING_PORT", 5432),
	Database: env.String("DB_REPORTING_DATABASE", "reporting"),
	Username: env.String("DB_REPORTING_USERNAME", "postgres"),
	Password: env.String("DB_REPORTING_PASSWORD", ""),
},
```

Then:

- **A whole model:** generate it with `--db=reporting`. The model gets
  `func (Report) Connection() string { return "reporting" }` and its migration gets
  `Connection: "reporting"`.
- **One call:** `orm.Query[Post](orm.On(ctx, "reporting"))`.
- **Migrations:** `gok migrate` runs every connection's migrations;
  `gok migrate --database=reporting` runs one.

## Transactions

```go
err := orm.Transaction(ctx, func(ctx context.Context) error {
	// every orm call with this ctx is in the transaction
	return nil // commit; an error rolls back
})
```

## Raw SQL

Write `?` placeholders on every driver. On Postgres, gok rewrites them to `$1, $2, ...`.

## Adding a driver

Implement `db.Driver` (`Name`, `Dialect`, `Open(db.ConnConfig)`) and add it to
`Drivers`. A driver for a new SQL dialect also needs a grammar in `schema/grammar.go`.

## Notes

- SQLite uses one connection (one writer at a time), WAL mode and foreign keys on.
- SQLite and Postgres run each migration in a transaction. MySQL and MariaDB
  commit DDL right away, so a failed migration can leave part of its changes
  behind: keep one change per migration there.
- Postgres: `Search` uses `ilike`, so it ignores case like MySQL does. The default
  `sslmode` is `prefer`; set `DB_SSLMODE=disable` or `require` as needed.
