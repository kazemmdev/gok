package pgsql

import (
	"testing"

	"github.com/kazemmdev/gok/db"
)

func TestDSN(t *testing.T) {
	got, err := DSN(db.ConnConfig{Host: "db", Database: "blog", Username: "app", Password: "p@ss", Charset: "utf8",
		Options: map[string]string{"sslmode": "disable"}})
	if err != nil {
		t.Fatal(err)
	}
	want := "postgres://app:p%40ss@db:5432/blog?client_encoding=utf8&sslmode=disable&timezone=UTC"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}
