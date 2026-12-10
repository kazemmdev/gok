package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	env := "APP_NAME=blog\nHTTP_PORT=9000\nDB_CONNECTION=PgSQL\nDB_HOST=db\nDB_DATABASE=blog\nDB_PASSWORD=secret\nAPP_DEBUG=maybe\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HTTP_PORT", "7000") // process env wins
	cfg, err := Load(dir)
	if err == nil {
		t.Fatal("want error for APP_DEBUG=maybe")
	}
	if cfg.App.Name != "blog" || cfg.HTTP.Port != 7000 {
		t.Fatalf("got %+v %+v", cfg.App, cfg.HTTP)
	}
	pg := cfg.DB.Connections["pgsql"]
	if cfg.DB.Default != "pgsql" || pg.Driver != "pgsql" || pg.Host != "db" || pg.Port != 5432 || pg.Database != "blog" || pg.Password != "secret" {
		t.Fatalf("db: %+v", cfg.DB)
	}
	if my := cfg.DB.Connections["mysql"]; my.Port != 3306 || my.Username != "root" {
		t.Fatalf("mysql defaults: %+v", my)
	}
	if lite := cfg.DB.Connections["sqlite"]; lite.Database != "blog" {
		t.Fatalf("sqlite: %+v", lite)
	}
}
