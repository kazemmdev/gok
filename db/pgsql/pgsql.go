// Package pgsql is the PostgreSQL driver (pgx).
//
//	"pgsql": {Driver: "pgsql", Host: "127.0.0.1", Port: 5432, Database: "blog", Username: "postgres", Password: "secret",
//		Options: map[string]string{"sslmode": "prefer"}}
//
// URL form: postgres://user:pass@host:5432/dbname?sslmode=disable. Options (and
// URL query parameters) are passed as connection parameters (sslmode,
// search_path, application_name, ...).
package pgsql

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/kazemmdev/gok/db"
)

// Driver is the "pgsql" driver; list it in Drivers in bootstrap/app.go.
var Driver db.Driver = driver{}

type driver struct{}

func (driver) Name() string        { return "pgsql" }
func (driver) Dialect() db.Dialect { return db.Postgres }

func (driver) Open(c db.ConnConfig) (*sql.DB, error) {
	dsn, err := DSN(c)
	if err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	return sqlDB, nil
}

// DSN converts connection settings into a postgres:// URL for pgx.
func DSN(c db.ConnConfig) (string, error) {
	c, err := c.WithURL()
	if err != nil {
		return "", fmt.Errorf("pgsql: %w", err)
	}
	host, port := c.Host, c.Port
	if host == "" {
		host = "127.0.0.1"
	}
	if port == 0 {
		port = 5432
	}
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: "/" + c.Database}
	if c.Username != "" {
		u.User = url.UserPassword(c.Username, c.Password)
	}
	q := url.Values{}
	if c.Charset != "" {
		q.Set("client_encoding", c.Charset)
	}
	q.Set("timezone", "UTC")
	for k, v := range c.Options {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
