package web

import (
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/kazemmdev/gok/config"
)

// Recover turns a panic into a 500 and logs the stack.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panic", "path", r.URL.Path, "error", fmt.Sprint(p), "stack", string(debug.Stack()))
				_ = writeJSON(w, http.StatusInternalServerError, envelope{Status: "Error", Message: "Server error."})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) { s.status = code; s.ResponseWriter.WriteHeader(code) }

// Logger logs one line per request.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", sw.status, "duration", time.Since(start).String())
	})
}

// CORS allows the listed origins ("*" allows any). Empty list disables it.
func CORS(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if len(origins) == 0 {
			return next
		}
		any := slices.Contains(origins, "*")
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (any || slices.Contains(origins, origin)) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Add("Vary", "Origin")
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-API-Key")
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// APIKey only lets requests through whose X-API-Key header (or
// "Authorization: Bearer <key>") equals key. An empty key rejects everything,
// so a missing setting fails closed. Useful between internal services.
func APIKey(key string) Middleware {
	return apiKey(func(*Ctx) string { return key })
}

// APIKeyFromEnv is APIKey with the key read from an env variable, such as
// "API_KEY", in .env or the process environment. Use it rather than
// os.Getenv, which does not see .env.
func APIKeyFromEnv(name string) Middleware {
	return apiKey(func(c *Ctx) string {
		cfg := config.From(c.Context())
		if cfg == nil || cfg.Env == nil {
			return ""
		}
		return cfg.Env.String(name, "")
	})
}

func apiKey(keyFor func(c *Ctx) string) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Ctx) error {
			key := keyFor(c)
			got := c.Header("X-API-Key")
			if got == "" {
				got = strings.TrimPrefix(c.Header("Authorization"), "Bearer ")
			}
			if key == "" || subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
				return c.Error(http.StatusUnauthorized, "Unauthenticated.", nil)
			}
			return next(c)
		}
	}
}
