package web_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kazemmdev/gok/apperr"
	"github.com/kazemmdev/gok/orm"
	"github.com/kazemmdev/gok/web"
)

type input struct {
	Title string `json:"title" validate:"required,max=5"`
}

func serve(r *web.Router, method, path, body string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return rec.Code, m
}

func TestRouterAndErrors(t *testing.T) {
	r := web.NewRouter()
	var order []string
	mw := func(name string) web.Middleware {
		return func(next web.HandlerFunc) web.HandlerFunc {
			return func(c *web.Ctx) error { order = append(order, name); return next(c) }
		}
	}
	r.Group("/api/v1", func(api *web.Router) {
		api.Get("/items/{id}", func(c *web.Ctx) error { return c.Success(map[string]string{"id": c.Param("id")}) })
		api.Post("/items", func(c *web.Ctx) error {
			var in input
			if err := c.Bind(&in); err != nil {
				return err
			}
			return c.Created(in)
		}, mw("route"))
		api.Get("/missing", func(c *web.Ctx) error { return orm.ErrNotFound })
		api.Get("/forbidden", func(c *web.Ctx) error { return apperr.Forbidden("nope") })
	}, mw("group"))

	code, body := serve(r, "GET", "/api/v1/items/42", "")
	if code != 200 || body["status"] != "Success" || body["payload"].(map[string]any)["id"] != "42" {
		t.Fatalf("get: %d %v", code, body)
	}
	code, body = serve(r, "POST", "/api/v1/items", `{"title":"toolong"}`)
	if code != 422 || body["errors"].(map[string]any)["title"] != "must be at most 5 characters" {
		t.Fatalf("validation: %d %v", code, body)
	}
	if strings.Join(order, ",") != "group,group,route" {
		t.Fatalf("middleware order: %v", order)
	}
	code, _ = serve(r, "POST", "/api/v1/items", `{"title":"ok"}`)
	if code != 201 {
		t.Fatalf("create: %d", code)
	}
	code, _ = serve(r, "POST", "/api/v1/items", `{bad json`)
	if code != 400 {
		t.Fatalf("bad json: %d", code)
	}
	code, body = serve(r, "GET", "/api/v1/missing", "")
	if code != 404 || body["status"] != "Error" {
		t.Fatalf("not found: %d %v", code, body)
	}
	code, body = serve(r, "GET", "/api/v1/forbidden", "")
	if code != 403 || body["message"] != "nope" {
		t.Fatalf("forbidden: %d %v", code, body)
	}
	code, _ = serve(r, "GET", "/nowhere", "")
	if code != http.StatusNotFound {
		t.Fatalf("unknown route: %d", code)
	}
}

func TestAPIKey(t *testing.T) {
	r := web.NewRouter()
	r.Get("/secret", func(c *web.Ctx) error { return c.Message("in") }, web.APIKey("k1"))
	req := httptest.NewRequest("GET", "/secret", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("no key: %d", rec.Code)
	}
	req.Header.Set("X-API-Key", "k1")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("with key: %d", rec.Code)
	}
}
