package schema

import (
	"context"
	"fmt"

	"github.com/kazemmdev/gok/db"
)

// Create creates a table on the connection in ctx.
func Create(ctx context.Context, table string, fn func(t *Blueprint)) error {
	b := &Blueprint{table: table, create: true}
	fn(b)
	return run(ctx, func(d db.Dialect) []string { return CompileCreate(b, d) })
}

// Alter changes an existing table: add columns, indexes, drop or rename columns.
// On SQLite, indexes on a dropped column are dropped first (SQLite refuses otherwise).
func Alter(ctx context.Context, table string, fn func(t *Blueprint)) error {
	b := &Blueprint{table: table}
	fn(b)
	q, d, err := db.Q(ctx)
	if err != nil {
		return err
	}
	var pre []string
	if d == db.SQLite {
		for _, cmd := range b.commands {
			if cmd.kind != "dropColumn" {
				continue
			}
			names, err := sqliteIndexesOn(ctx, q, table, cmd.name)
			if err != nil {
				return err
			}
			for _, n := range names {
				pre = append(pre, "drop index "+d.Quote(n))
			}
		}
	}
	return run(ctx, func(d db.Dialect) []string { return append(pre, CompileAlter(b, d)...) })
}

func sqliteIndexesOn(ctx context.Context, q db.Querier, table, column string) ([]string, error) {
	rows, err := q.QueryContext(ctx, "select name from sqlite_master where type = 'index' and tbl_name = ? and sql is not null", table)
	if err != nil {
		return nil, err
	}
	var indexes []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return nil, err
		}
		indexes = append(indexes, n)
	}
	rows.Close()
	var out []string
	for _, idx := range indexes {
		var n int
		err := q.QueryRowContext(ctx, "select count(*) from pragma_index_info(?) where name = ?", idx, column).Scan(&n)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			out = append(out, idx)
		}
	}
	return out, nil
}

// Drop drops a table.
func Drop(ctx context.Context, table string) error {
	return run(ctx, func(d db.Dialect) []string { return []string{"drop table " + d.Quote(table)} })
}

// DropIfExists drops a table if it exists.
func DropIfExists(ctx context.Context, table string) error {
	return run(ctx, func(d db.Dialect) []string { return []string{"drop table if exists " + d.Quote(table)} })
}

// Rename renames a table.
func Rename(ctx context.Context, from, to string) error {
	return run(ctx, func(d db.Dialect) []string {
		return []string{fmt.Sprintf("alter table %s rename to %s", d.Quote(from), d.Quote(to))}
	})
}

// Exec runs raw SQL, for anything the builder does not cover.
func Exec(ctx context.Context, sql string, args ...any) error {
	q, _, err := db.Q(ctx)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, sql, args...)
	return err
}

// HasTable reports whether a table exists.
func HasTable(ctx context.Context, table string) (bool, error) {
	q, d, err := db.Q(ctx)
	if err != nil {
		return false, err
	}
	query := "select count(*) from sqlite_master where type = 'table' and name = ?"
	switch d {
	case db.MySQL:
		query = "select count(*) from information_schema.tables where table_schema = database() and table_name = ?"
	case db.Postgres:
		query = "select count(*) from information_schema.tables where table_schema = current_schema() and table_name = ?"
	}
	var n int
	err = q.QueryRowContext(ctx, query, table).Scan(&n)
	return n > 0, err
}

// Tables lists the tables in the current database.
func Tables(ctx context.Context) ([]string, error) {
	q, d, err := db.Q(ctx)
	if err != nil {
		return nil, err
	}
	query := "select name from sqlite_master where type = 'table' and name not like 'sqlite_%' order by name"
	switch d {
	case db.MySQL:
		query = "select table_name from information_schema.tables where table_schema = database() and table_type = 'BASE TABLE' order by table_name"
	case db.Postgres:
		query = "select table_name from information_schema.tables where table_schema = current_schema() and table_type = 'BASE TABLE' order by table_name"
	}
	rows, err := q.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// DropAllTables drops every table, ignoring foreign keys. Used by migrate:fresh.
func DropAllTables(ctx context.Context) error {
	conn, err := db.Current(ctx)
	if err != nil {
		return err
	}
	tables, err := Tables(ctx)
	if err != nil {
		return err
	}
	if conn.Dialect == db.Postgres { // cascade drops the foreign keys that point at each table
		for _, t := range tables {
			if err := Exec(ctx, "drop table if exists "+conn.Dialect.Quote(t)+" cascade"); err != nil {
				return err
			}
		}
		return nil
	}
	c, err := conn.DB.Conn(ctx) // one session, so the foreign-key switch applies to every drop
	if err != nil {
		return err
	}
	defer c.Close()
	off, on := "PRAGMA foreign_keys = OFF", "PRAGMA foreign_keys = ON"
	if conn.Dialect == db.MySQL {
		off, on = "SET FOREIGN_KEY_CHECKS = 0", "SET FOREIGN_KEY_CHECKS = 1"
	}
	if _, err := c.ExecContext(ctx, off); err != nil {
		return err
	}
	defer c.ExecContext(ctx, on) //nolint:errcheck
	for _, t := range tables {
		if _, err := c.ExecContext(ctx, "drop table if exists "+conn.Dialect.Quote(t)); err != nil {
			return err
		}
	}
	return nil
}

func run(ctx context.Context, compile func(db.Dialect) []string) error {
	q, d, err := db.Q(ctx)
	if err != nil {
		return err
	}
	for _, stmt := range compile(d) {
		if _, err := q.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("schema: %w\n  sql: %s", err, stmt)
		}
	}
	return nil
}
