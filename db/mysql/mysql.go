// Package mysql has the MySQL and MariaDB drivers.
//
//	"mysql": {Driver: "mysql", Host: "127.0.0.1", Port: 3306, Database: "blog", Username: "root", Password: "secret"}
//
// URL form: mysql://user:pass@host:3306/dbname?param=value. Options (and URL
// query parameters) are passed to the driver as DSN parameters (tls, timeout, ...).
package mysql

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	gomysql "github.com/go-sql-driver/mysql"
	"github.com/kazemmdev/gok/db"
)

// Driver is the "mysql" driver; list it in Drivers in bootstrap/app.go.
var Driver db.Driver = driver{name: "mysql"}

// MariaDB is the "mariadb" driver. It shares the MySQL protocol and grammar.
var MariaDB db.Driver = driver{name: "mariadb"}

type driver struct{ name string }

func (d driver) Name() string      { return d.name }
func (driver) Dialect() db.Dialect { return db.MySQL }

func (driver) Open(c db.ConnConfig) (*sql.DB, error) {
	cfg, err := DSN(c)
	if err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	return sqlDB, nil
}

// DSN converts connection settings into a go-sql-driver config.
func DSN(c db.ConnConfig) (*gomysql.Config, error) {
	c, err := c.WithURL()
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	cfg := gomysql.NewConfig()
	cfg.User = c.Username
	cfg.Passwd = c.Password
	cfg.Net = "tcp"
	host, port := c.Host, c.Port
	if host == "" {
		host = "127.0.0.1"
	}
	if port == 0 {
		port = 3306
	}
	cfg.Addr = net.JoinHostPort(host, strconv.Itoa(port))
	cfg.DBName = c.Database
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Params = map[string]string{}
	charset := c.Charset
	if charset == "" {
		charset = "utf8mb4"
	}
	cfg.Params["charset"] = charset
	if c.Collation != "" {
		cfg.Collation = c.Collation
	}
	if len(c.Options) == 0 {
		return cfg, nil
	}
	// Options go through the driver's own parser, so known ones (tls,
	// timeout, loc...) are applied and the rest become session variables.
	q := url.Values{}
	for k, v := range c.Options {
		q.Set(k, v)
	}
	base := cfg.FormatDSN()
	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	out, err := gomysql.ParseDSN(base + sep + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("mysql: options: %w", err)
	}
	return out, nil
}
