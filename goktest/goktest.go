// Package goktest runs a gok app against a fresh in-memory SQLite database,
// with every migration applied, for feature tests:
//
//	func TestCreatePost(t *testing.T) {
//		app := goktest.New(t, bootstrap.App())
//		res := app.Post("/api/v1/posts", map[string]any{"title": "Hello"})
//		res.AssertStatus(201)
//		if res.Payload()["title"] != "Hello" { t.Fatal(res.Body) }
//	}
package goktest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/auth"
	"github.com/kazemmdev/gok/config"
	"github.com/kazemmdev/gok/db"
	"github.com/kazemmdev/gok/db/sqlite"
)

// App wraps a gok app for tests.
type App struct {
	*gok.App
	t       *testing.T
	handler http.Handler
	Headers map[string]string // sent with every request
}

// New builds the app on in-memory SQLite (every connection, whatever its
// driver) and migrates it.
// Values in env override defaults (e.g. "API_KEY": "secret").
func New(t *testing.T, opts gok.Options, env ...map[string]string) *App {
	t.Helper()
	values := map[string]string{"APP_ENV": "testing", "APP_DEBUG": "true", "APP_KEY": "goktest-key-only-for-signing-in-tests"}
	for _, e := range env {
		for k, v := range e {
			values[k] = v
		}
	}
	cfg := config.FromEnv(config.NewEnv(values))
	opts.Drivers = []db.Driver{sqlite.Driver}
	userConfigure := opts.Configure
	opts.Configure = func(c *config.Config) {
		if userConfigure != nil {
			userConfigure(c)
		}
		// Tests always use in-memory SQLite: one database per connection
		// name, whatever driver config/database.go gives it.
		memory := db.ConnConfig{Driver: "sqlite", Database: ":memory:"}
		conns := map[string]db.ConnConfig{c.DB.Default: memory}
		for _, m := range opts.Migrations {
			if m.Connection != "" {
				conns[m.Connection] = memory
			}
		}
		c.DB.Connections = conns
	}
	a, err := gok.NewWithConfig(opts, cfg)
	if err != nil {
		t.Fatalf("goktest: %v", err)
	}
	t.Cleanup(func() { a.Close() })
	m := a.Migrator()
	m.Out = nil
	if err := m.Migrate(a.Context(context.Background()), ""); err != nil {
		t.Fatalf("goktest: migrate: %v", err)
	}
	return &App{App: a, t: t, handler: a.Handler(), Headers: map[string]string{}}
}

// Ctx is a context with the test database, for calling actions directly.
func (a *App) Ctx() context.Context { return a.Context(context.Background()) }

// ActingAs sends every following request with a token for subject, the
// user's public id, as if that user had logged in.
func (a *App) ActingAs(subject string) *App {
	a.t.Helper()
	token, err := auth.Issue(a.Ctx(), subject)
	if err != nil {
		a.t.Fatalf("goktest: %v", err)
	}
	a.Headers["Authorization"] = "Bearer " + token.Value
	return a
}

// Response is a recorded response.
type Response struct {
	t      *testing.T
	Status int
	Body   []byte
}

func (a *App) Get(path string) *Response            { return a.Do("GET", path, nil) }
func (a *App) Post(path string, body any) *Response { return a.Do("POST", path, body) }
func (a *App) Put(path string, body any) *Response  { return a.Do("PUT", path, body) }
func (a *App) Delete(path string) *Response         { return a.Do("DELETE", path, nil) }

// Do sends a request; body is JSON-encoded unless it is nil.
func (a *App) Do(method, path string, body any) *Response {
	a.t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			a.t.Fatalf("goktest: encode body: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range a.Headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return &Response{t: a.t, Status: rec.Code, Body: rec.Body.Bytes()}
}

// AssertStatus fails the test when the status differs.
func (r *Response) AssertStatus(want int) *Response {
	r.t.Helper()
	if r.Status != want {
		r.t.Fatalf("status = %d, want %d\nbody: %s", r.Status, want, r.Body)
	}
	return r
}

// JSON decodes the whole body.
func (r *Response) JSON() map[string]any {
	r.t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		r.t.Fatalf("goktest: body is not JSON: %v\n%s", err, r.Body)
	}
	return m
}

// Payload returns body.payload as an object.
func (r *Response) Payload() map[string]any {
	r.t.Helper()
	p, _ := r.JSON()["payload"].(map[string]any)
	return p
}

// Errors returns body.errors (validation messages per field).
func (r *Response) Errors() map[string]any {
	r.t.Helper()
	e, _ := r.JSON()["errors"].(map[string]any)
	return e
}

// Decode decodes body.payload into v.
func (r *Response) Decode(v any) {
	r.t.Helper()
	var env struct {
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(r.Body, &env); err != nil {
		r.t.Fatalf("goktest: %v", err)
	}
	if err := json.Unmarshal(env.Payload, v); err != nil {
		r.t.Fatalf("goktest: decode payload: %v\n%s", err, r.Body)
	}
}
