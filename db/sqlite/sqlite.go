// Package sqlite is the SQLite driver (pure Go, no cgo).
//
//	"sqlite": {Driver: "sqlite", Database: "storage/app.db"}   // or ":memory:"
//
// A URL also works: sqlite:storage/app.db, sqlite:///abs/path.db, sqlite::memory:
package sqlite

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kazemmdev/gok/db"
	_ "modernc.org/sqlite"
)

// Driver is listed in Drivers in bootstrap/app.go. Its name is "sqlite".
var Driver db.Driver = driver{}

type driver struct{}

func (driver) Name() string        { return "sqlite" }
func (driver) Dialect() db.Dialect { return db.SQLite }

func (driver) Open(c db.ConnConfig) (*sql.DB, error) {
	path := c.Database
	if c.URL != "" {
		path = strings.TrimPrefix(strings.TrimPrefix(c.URL, "sqlite:"), "//")
	}
	params := "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_time_format=sqlite"
	var dsn string
	if path == ":memory:" || path == "" {
		dsn = "file::memory:?" + params
	} else {
		if dir := filepath.Dir(path); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("sqlite: create %s: %w", dir, err)
			}
		}
		dsn = "file:" + path + "?" + params + "&_pragma=journal_mode(WAL)"
	}
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite allows one writer at a time; a single connection avoids
	// "database is locked" errors and keeps :memory: databases shared.
	sqlDB.SetMaxOpenConns(1)
	return sqlDB, nil
}
