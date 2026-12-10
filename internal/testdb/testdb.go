// Package testdb opens databases for the framework's own tests: in-memory
// SQLite always, plus MySQL when GOK_TEST_MYSQL_URL is set and PostgreSQL
// when GOK_TEST_PGSQL_URL is set.
package testdb

import (
	"context"
	"os"
	"testing"

	"github.com/kazemmdev/gok/db"
	"github.com/kazemmdev/gok/db/mysql"
	"github.com/kazemmdev/gok/db/pgsql"
	"github.com/kazemmdev/gok/db/sqlite"
	"github.com/kazemmdev/gok/schema"
)

// Each runs fn once per available driver with a ctx whose default connection is empty.
func Each(t *testing.T, fn func(t *testing.T, ctx context.Context)) {
	conns := map[string]db.ConnConfig{"sqlite": {Driver: "sqlite", Database: ":memory:"}}
	if u := os.Getenv("GOK_TEST_MYSQL_URL"); u != "" {
		conns["mysql"] = db.ConnConfig{Driver: "mysql", URL: u}
	}
	if u := os.Getenv("GOK_TEST_PGSQL_URL"); u != "" {
		conns["pgsql"] = db.ConnConfig{Driver: "pgsql", URL: u}
	}
	for name, c := range conns {
		t.Run(name, func(t *testing.T) {
			cfg := db.Config{Default: "main", Connections: map[string]db.ConnConfig{"main": c}}
			m, err := db.NewManager([]db.Driver{sqlite.Driver, mysql.Driver, pgsql.Driver}, cfg)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { m.Close() })
			ctx := db.WithManager(context.Background(), m)
			if err := schema.DropAllTables(ctx); err != nil {
				t.Fatal(err)
			}
			fn(t, ctx)
		})
	}
}
