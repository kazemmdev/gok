// Package db manages named database connections and carries the current
// connection (and transaction) through context.Context.
//
// Connections are configured like Laravel's config/database.php: each has a
// name and a driver, plus host, port, database, username and password. A
// service lists them in config/database.go and picks the default one with
// DB_CONNECTION:
//
//	DB_CONNECTION=mysql
//	DB_HOST=127.0.0.1
//	DB_PORT=3306
//	DB_DATABASE=blog
//	DB_USERNAME=root
//	DB_PASSWORD=secret
//
// Only drivers passed to NewManager are compiled into the binary.
// Connections are opened the first time they are used.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// Dialect identifies the SQL flavour of a connection.
type Dialect int

const (
	SQLite Dialect = iota + 1
	MySQL          // MySQL and MariaDB
	Postgres
)

func (d Dialect) String() string {
	switch d {
	case SQLite:
		return "sqlite"
	case MySQL:
		return "mysql"
	case Postgres:
		return "pgsql"
	}
	return "unknown"
}

// Quote quotes an identifier. "posts.title" becomes "posts"."title".
// A "*" part is left as is.
func (d Dialect) Quote(name string) string {
	q := `"`
	if d == MySQL {
		q = "`"
	}
	parts := strings.Split(name, ".")
	for i, p := range parts {
		if p == "*" {
			continue
		}
		parts[i] = q + strings.ReplaceAll(p, q, q+q) + q
	}
	return strings.Join(parts, ".")
}

// Rebind rewrites ? placeholders for the dialect: Postgres gets $1, $2, ...
// Question marks inside quoted strings and identifiers are left alone.
func (d Dialect) Rebind(query string) string {
	if d != Postgres || !strings.Contains(query, "?") {
		return query
	}
	var sb strings.Builder
	n := 0
	var quote byte
	for i := 0; i < len(query); i++ {
		c := query[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '?':
			n++
			fmt.Fprintf(&sb, "$%d", n)
			continue
		}
		sb.WriteByte(c)
	}
	return sb.String()
}

// Driver opens connections of one kind (sqlite, mysql, mariadb, pgsql).
type Driver interface {
	Name() string // the value of ConnConfig.Driver
	Dialect() Dialect
	Open(c ConnConfig) (*sql.DB, error)
}

// Querier is satisfied by *sql.DB and *sql.Tx.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Conn is one named, open connection.
type Conn struct {
	Name    string
	Driver  string
	DB      *sql.DB
	Dialect Dialect
}

// Manager holds every configured connection and opens each on first use.
type Manager struct {
	cfg     Config
	drivers map[string]Driver
	mu      sync.Mutex
	conns   map[string]*Conn
}

// NewManager checks the config and opens the default connection. The other
// connections are opened the first time they are used.
func NewManager(drivers []Driver, cfg Config) (*Manager, error) {
	m := &Manager{cfg: cfg, drivers: map[string]Driver{}, conns: map[string]*Conn{}}
	for _, d := range drivers {
		m.drivers[d.Name()] = d
	}
	if len(cfg.Connections) == 0 {
		return m, nil
	}
	if _, ok := cfg.Connections[cfg.Default]; !ok {
		return nil, fmt.Errorf("db: DB_CONNECTION=%s, but there is no %q connection in config/database.go (have: %s)",
			cfg.Default, cfg.Default, strings.Join(cfg.Names(), ", "))
	}
	if _, err := m.Conn(""); err != nil {
		return nil, err
	}
	return m, nil
}

// Default returns the name of the default connection.
func (m *Manager) Default() string { return m.cfg.Default }

// Names returns the configured connection names, sorted.
func (m *Manager) Names() []string { return m.cfg.Names() }

// Conn returns a connection by name, opening it if needed; "" means the default one.
func (m *Manager) Conn(name string) (*Conn, error) {
	if name == "" {
		name = m.cfg.Default
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.conns[name]; ok {
		return c, nil
	}
	cc, ok := m.cfg.Connections[name]
	if !ok {
		return nil, fmt.Errorf("db: connection %q is not configured (add it to config/database.go)", name)
	}
	drv, ok := m.drivers[cc.Driver]
	if !ok {
		return nil, fmt.Errorf("db: connection %q uses driver %q, which is not compiled in: add %s.Driver to Drivers in bootstrap/app.go", name, cc.Driver, driverPackage(cc.Driver))
	}
	sqlDB, err := drv.Open(cc)
	if err != nil {
		return nil, fmt.Errorf("db: connection %q: %w", name, err)
	}
	c := &Conn{Name: name, Driver: cc.Driver, DB: sqlDB, Dialect: drv.Dialect()}
	m.conns[name] = c
	return c, nil
}

func driverPackage(name string) string {
	if name == "mariadb" {
		return "mysql.MariaDB (package gok/db/mysql), or mysql"
	}
	return name
}

// Close closes every opened connection.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var errs []error
	for name, c := range m.conns {
		errs = append(errs, c.DB.Close())
		delete(m.conns, name)
	}
	return errors.Join(errs...)
}

type (
	managerKey struct{}
	useKey     struct{}
	txKey      struct{}
)

// WithManager stores the manager in ctx. gok does this for every request and command.
func WithManager(ctx context.Context, m *Manager) context.Context {
	return context.WithValue(ctx, managerKey{}, m)
}

// ManagerFrom returns the manager stored in ctx, or nil.
func ManagerFrom(ctx context.Context) *Manager {
	m, _ := ctx.Value(managerKey{}).(*Manager)
	return m
}

// Use selects the named connection for everything that runs with the returned ctx.
func Use(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, useKey{}, name)
}

// Current returns the connection selected in ctx (or the default one).
func Current(ctx context.Context) (*Conn, error) {
	m := ManagerFrom(ctx)
	if m == nil {
		return nil, errors.New("db: no connection manager in context (use the request context or app.Context)")
	}
	name, _ := ctx.Value(useKey{}).(string)
	return m.Conn(name)
}

type txState struct {
	conn string
	tx   *sql.Tx
}

// Q returns what to run queries on: the open transaction for the current
// connection if there is one, otherwise the connection pool.
func Q(ctx context.Context) (Querier, Dialect, error) {
	c, err := Current(ctx)
	if err != nil {
		return nil, 0, err
	}
	var q Querier = c.DB
	if st, ok := ctx.Value(txKey{}).(*txState); ok && st.conn == c.Name {
		q = st.tx
	}
	if c.Dialect == Postgres {
		q = rebinder{q, c.Dialect}
	}
	return q, c.Dialect, nil
}

// Transaction runs fn inside a transaction on the current connection.
// Queries made with the ctx passed to fn join it. It commits when fn returns
// nil and rolls back otherwise. Nested calls reuse the outer transaction.
func Transaction(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	c, err := Current(ctx)
	if err != nil {
		return err
	}
	if st, ok := ctx.Value(txKey{}).(*txState); ok && st.conn == c.Name {
		return fn(ctx)
	}
	tx, err := c.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err = fn(context.WithValue(ctx, txKey{}, &txState{conn: c.Name, tx: tx})); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// rebinder rewrites ? placeholders for dialects that number them.
type rebinder struct {
	q Querier
	d Dialect
}

func (r rebinder) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return r.q.ExecContext(ctx, r.d.Rebind(query), args...)
}

func (r rebinder) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return r.q.QueryContext(ctx, r.d.Rebind(query), args...)
}

func (r rebinder) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return r.q.QueryRowContext(ctx, r.d.Rebind(query), args...)
}
