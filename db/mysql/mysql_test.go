package mysql

import (
	"strings"
	"testing"

	"github.com/kazemmdev/gok/db"
)

func TestDSN(t *testing.T) {
	cfg, err := DSN(db.ConnConfig{Host: "db", Database: "blog", Username: "root", Password: "p@ss/word", Collation: "utf8mb4_unicode_ci",
		Options: map[string]string{"timeout": "5s"}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "db:3306" || cfg.DBName != "blog" || cfg.Passwd != "p@ss/word" || !cfg.ParseTime || cfg.Timeout.String() != "5s" || !strings.Contains(cfg.FormatDSN(), "charset=utf8mb4") {
		t.Fatalf("got %+v", cfg)
	}
	cfg, err = DSN(db.ConnConfig{URL: "mysql://u:p@h:3307/other", Host: "db", Database: "blog"})
	if err != nil || cfg.Addr != "h:3307" || cfg.DBName != "other" || cfg.User != "u" {
		t.Fatalf("url: %+v %v", cfg, err)
	}
	if MariaDB.Name() != "mariadb" || MariaDB.Dialect() != db.MySQL {
		t.Fatal("mariadb driver")
	}
}
