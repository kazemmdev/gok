package db

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// Config is the database section of a service: what config/database.go returns.
type Config struct {
	Default     string                // name of the default connection (DB_CONNECTION)
	Connections map[string]ConnConfig // name -> settings
}

// Names returns the connection names, sorted.
func (c Config) Names() []string {
	names := make([]string, 0, len(c.Connections))
	for n := range c.Connections {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ConnConfig describes one connection, like an entry of Laravel's
// 'connections' array. Driver picks the driver; the other fields are read by it.
type ConnConfig struct {
	Driver    string // sqlite, mysql, mariadb, pgsql
	URL       string // optional; when set, its parts override the fields below
	Host      string
	Port      int
	Database  string // the database name, or the file path for sqlite
	Username  string
	Password  string
	Charset   string
	Collation string
	Options   map[string]string // extra driver parameters: sslmode, tls, timeout, ...
}

// WithURL returns c with the parts of c.URL (user, password, host, port,
// database and query parameters) copied over its fields. The URL's scheme is
// ignored: the driver is always c.Driver.
func (c ConnConfig) WithURL() (ConnConfig, error) {
	if c.URL == "" {
		return c, nil
	}
	u, err := url.Parse(c.URL)
	if err != nil {
		return c, fmt.Errorf("bad url: %w", err)
	}
	if u.User != nil {
		c.Username = u.User.Username()
		if p, ok := u.User.Password(); ok {
			c.Password = p
		}
	}
	if h := u.Hostname(); h != "" {
		c.Host = h
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			return c, fmt.Errorf("bad url port %q", p)
		}
		c.Port = n
	}
	if db := strings.TrimPrefix(u.Path, "/"); db != "" {
		c.Database = db
	}
	if q := u.Query(); len(q) > 0 {
		opts := make(map[string]string, len(c.Options)+len(q))
		for k, v := range c.Options {
			opts[k] = v
		}
		for k := range q {
			opts[k] = q.Get(k)
		}
		c.Options = opts
	}
	return c, nil
}
