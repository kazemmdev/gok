package gok_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/db"
	"github.com/kazemmdev/gok/db/sqlite"
	"github.com/kazemmdev/gok/web"
)

// A key that is only in .env, not in the process environment, must work.
func TestAPIKeyFromDotEnv(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("GOK_TEST_API_KEY=k1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	app, err := gok.New(gok.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Routes: func(r *web.Router) {
			in := func(c *web.Ctx) error { return c.Message("in") }
			r.Get("/in", in, web.APIKeyFromEnv("GOK_TEST_API_KEY"))
			r.Get("/unset", in, web.APIKeyFromEnv("GOK_TEST_NO_SUCH_KEY"))
		},
	}, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	for _, c := range []struct {
		path, key string
		want      int
	}{{"/in", "k1", 200}, {"/in", "nope", 401}, {"/in", "", 401}, {"/unset", "", 401}} {
		req := httptest.NewRequest("GET", "/api/v1"+c.path, nil)
		req.Header.Set("X-API-Key", c.key)
		rec := httptest.NewRecorder()
		app.Handler().ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s with %q: %d, want %d", c.path, c.key, rec.Code, c.want)
		}
	}
}
