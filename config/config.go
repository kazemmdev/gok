// Package config loads a service's settings from .env and the process
// environment into a small typed struct.
//
// Process environment always wins over .env, so the same binary can be
// configured by a file in development and by real env vars in production.
package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/kazemmdev/gok/db"
)

// Config is everything gok itself needs. Read your own values through Env.
type Config struct {
	App  App
	HTTP HTTP
	Auth Auth
	DB   db.Config // set from Options.Database, or the default Database(env)
	Env  *Env
}

// App describes the service.
type App struct {
	Name  string
	Env   string // local, testing, production...
	Key   string
	Debug bool
}

// IsProduction reports whether APP_ENV is "production".
func (a App) IsProduction() bool { return a.Env == "production" }

// HTTP holds server settings.
type HTTP struct {
	Host        string
	Port        int
	Prefix      string   // API prefix, e.g. /api/v1
	CORSOrigins []string // empty means CORS is off
}

// Auth holds token settings (package auth).
type Auth struct {
	Secret string        // JWT_SECRET, or APP_KEY when that is unset
	TTL    time.Duration // how long a token works; JWT_TTL is in minutes
}

// Addr is host:port for net/http.
func (h HTTP) Addr() string { return fmt.Sprintf("%s:%d", h.Host, h.Port) }

// Load reads dir/.env (if present) and the process environment.
// When APP_ENV=testing, dir/.env.testing is read first.
// All invalid values are reported together in the returned error.
func Load(dir string) (*Config, error) {
	env, err := ReadEnv(dir)
	if err != nil {
		return nil, err
	}
	cfg := FromEnv(env)
	return cfg, env.Err()
}

// FromEnv builds a Config from already-read values.
func FromEnv(env *Env) *Config {
	cfg := &Config{
		Env: env,
		App: App{
			Name:  env.String("APP_NAME", "gok"),
			Env:   env.String("APP_ENV", "local"),
			Key:   env.String("APP_KEY", ""),
			Debug: env.Bool("APP_DEBUG", false),
		},
		HTTP: HTTP{
			Host:        env.String("HTTP_HOST", "0.0.0.0"),
			Port:        env.Int("HTTP_PORT", 8080),
			Prefix:      env.String("API_PREFIX", "/api/v1"),
			CORSOrigins: env.List("CORS_ORIGINS"),
		},
		Auth: Auth{
			Secret: env.String("JWT_SECRET", env.String("APP_KEY", "")),
			TTL:    time.Duration(env.Int("JWT_TTL", 60)) * time.Minute,
		},
		DB: Database(env),
	}
	return cfg
}

type ctxKey struct{}

// With attaches cfg to ctx; the app does this for every request and command.
func With(ctx context.Context, cfg *Config) context.Context {
	return context.WithValue(ctx, ctxKey{}, cfg)
}

// From returns the config attached to ctx, or nil.
func From(ctx context.Context) *Config {
	cfg, _ := ctx.Value(ctxKey{}).(*Config)
	return cfg
}

// Env is a read view over .env merged with the process environment.
// Bad values fall back to the default and are collected; Err returns them all.
type Env struct {
	values map[string]string
	errs   []error
}

// NewEnv builds an Env from a map (handy in tests).
func NewEnv(values map[string]string) *Env {
	if values == nil {
		values = map[string]string{}
	}
	return &Env{values: values}
}

// ReadEnv merges dir/.env (and dir/.env.testing when APP_ENV=testing) with os.Environ.
func ReadEnv(dir string) (*Env, error) {
	values := map[string]string{}
	files := []string{".env"}
	if os.Getenv("APP_ENV") == "testing" {
		files = []string{".env.testing", ".env"}
	}
	for i := len(files) - 1; i >= 0; i-- { // later files in the list have lower priority
		path := filepath.Join(dir, files[i])
		m, err := godotenv.Read(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("config: read %s: %w", path, err)
		}
		for k, v := range m {
			values[k] = v
		}
	}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			values[k] = v
		}
	}
	return &Env{values: values}, nil
}

// Lookup returns a raw value and whether it was set.
func (e *Env) Lookup(key string) (string, bool) {
	v, ok := e.values[key]
	return v, ok
}

// Set overrides a value (used by tests and Configure hooks).
func (e *Env) Set(key, value string) { e.values[key] = value }

// String returns the value or def when unset or empty.
func (e *Env) String(key, def string) string {
	if v, ok := e.values[key]; ok && v != "" {
		return v
	}
	return def
}

// Int parses an integer value.
func (e *Env) Int(key string, def int) int {
	v, ok := e.values[key]
	if !ok || v == "" {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		e.errs = append(e.errs, fmt.Errorf("%s: %q is not an integer", key, v))
		return def
	}
	return n
}

// Bool parses true/false/1/0/yes/no.
func (e *Env) Bool(key string, def bool) bool {
	v, ok := e.values[key]
	if !ok || v == "" {
		return def
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	e.errs = append(e.errs, fmt.Errorf("%s: %q is not a boolean", key, v))
	return def
}

// List splits a comma-separated value, dropping empty items.
func (e *Env) List(key string) []string {
	var out []string
	for _, p := range strings.Split(e.values[key], ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Err returns every invalid value seen so far, or nil.
func (e *Env) Err() error {
	if len(e.errs) == 0 {
		return nil
	}
	return fmt.Errorf("config: invalid environment:\n  %w", errors.Join(e.errs...))
}
