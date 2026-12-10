package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
)

func TestRebind(t *testing.T) {
	got := Postgres.Rebind(`select * from "a?" where x = ? and y = '?' and z in (?, ?)`)
	want := `select * from "a?" where x = $1 and y = '?' and z in ($2, $3)`
	if got != want {
		t.Fatalf("got %s", got)
	}
	if q := MySQL.Rebind("x = ?"); q != "x = ?" {
		t.Fatalf("mysql changed: %s", q)
	}
}

func TestWithURL(t *testing.T) {
	c := ConnConfig{Driver: "pgsql", URL: "postgres://u:p%40ss@db:6543/app?sslmode=disable", Host: "127.0.0.1", Port: 5432,
		Options: map[string]string{"sslmode": "prefer", "search_path": "public"}}
	got, err := c.WithURL()
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "u" || got.Password != "p@ss" || got.Host != "db" || got.Port != 6543 || got.Database != "app" ||
		got.Options["sslmode"] != "disable" || got.Options["search_path"] != "public" {
		t.Fatalf("got %+v", got)
	}
	if c.Options["sslmode"] != "prefer" {
		t.Fatal("WithURL changed the original options")
	}
}

type fakeDriver struct{ opened *int }

func (fakeDriver) Name() string     { return "fake" }
func (fakeDriver) Dialect() Dialect { return SQLite }
func (f fakeDriver) Open(ConnConfig) (*sql.DB, error) {
	*f.opened++
	return sql.OpenDB(noConnector{}), nil
}

// noConnector never connects; the manager must not need it to.
type noConnector struct{}

func (noConnector) Connect(context.Context) (driver.Conn, error) { return nil, errors.New("no") }
func (noConnector) Driver() driver.Driver                        { return nil }

func TestManagerOpensLazily(t *testing.T) {
	opened := 0
	cfg := Config{Default: "main", Connections: map[string]ConnConfig{
		"main":  {Driver: "fake"},
		"other": {Driver: "fake"},
		"pg":    {Driver: "pgsql"}, // not compiled in: fine until used
	}}
	m, err := NewManager([]Driver{fakeDriver{&opened}}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if opened != 1 {
		t.Fatalf("opened %d connections at start, want only the default", opened)
	}
	if _, err := m.Conn("other"); err != nil || opened != 2 {
		t.Fatalf("other: %v (opened %d)", err, opened)
	}
	if _, err := m.Conn("other"); err != nil || opened != 2 {
		t.Fatal("a connection must be opened once")
	}
	if _, err := m.Conn("pg"); err == nil || !strings.Contains(err.Error(), `driver "pgsql"`) {
		t.Fatalf("want unregistered driver error, got %v", err)
	}
	if _, err := NewManager(nil, Config{Default: "mysql", Connections: cfg.Connections}); err == nil || !strings.Contains(err.Error(), "DB_CONNECTION=mysql") {
		t.Fatalf("want missing default error, got %v", err)
	}
}
