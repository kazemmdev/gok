// Package web is gok's JSON API layer: a router on net/http and a small
// request context with bind/validate and an envelope for responses.
//
// Every response is JSON in one of two shapes:
//
//	{"status": "Success", "payload": ...}
//	{"status": "Error", "message": "...", "errors": {"field": "message"}}
package web

import (
	"net/http"
	"sort"
	"strings"
)

// HandlerFunc handles a request. Return an error instead of writing one:
// the router renders it with the right status.
type HandlerFunc func(c *Ctx) error

// Middleware wraps a handler.
type Middleware func(next HandlerFunc) HandlerFunc

// ResourceHandler gives the five conventional CRUD routes:
//
//	GET    /posts        Index
//	POST   /posts        Store
//	GET    /posts/{id}   Show
//	PUT    /posts/{id}   Update  (PATCH too)
//	DELETE /posts/{id}   Destroy
type ResourceHandler interface {
	Index(c *Ctx) error
	Store(c *Ctx) error
	Show(c *Ctx) error
	Update(c *Ctx) error
	Destroy(c *Ctx) error
}

// Route is one registered route, for route:list.
type Route struct {
	Method string
	Path   string
}

// Router registers routes. Groups share the same underlying mux.
type Router struct {
	mux    *http.ServeMux
	prefix string
	mws    []Middleware
	routes *[]Route
	errs   ErrorRenderer
}

// ErrorRenderer turns a handler error into a response; set by the app.
type ErrorRenderer func(c *Ctx, err error)

// NewRouter makes an empty router.
func NewRouter() *Router {
	return &Router{mux: http.NewServeMux(), routes: &[]Route{}, errs: RenderError}
}

// SetErrorRenderer replaces how errors are rendered (default RenderError).
func (r *Router) SetErrorRenderer(fn ErrorRenderer) { r.errs = fn }

// Use adds middleware to routes registered after this call on this router and its groups.
func (r *Router) Use(mws ...Middleware) { r.mws = append(r.mws, mws...) }

// Group registers routes under a prefix with extra middleware.
func (r *Router) Group(prefix string, fn func(r *Router), mws ...Middleware) {
	g := &Router{
		mux:    r.mux,
		prefix: joinPath(r.prefix, prefix),
		mws:    append(append([]Middleware{}, r.mws...), mws...),
		routes: r.routes,
		errs:   r.errs,
	}
	fn(g)
}

func (r *Router) Get(path string, h HandlerFunc, mws ...Middleware) { r.Handle("GET", path, h, mws...) }
func (r *Router) Post(path string, h HandlerFunc, mws ...Middleware) {
	r.Handle("POST", path, h, mws...)
}
func (r *Router) Put(path string, h HandlerFunc, mws ...Middleware) { r.Handle("PUT", path, h, mws...) }
func (r *Router) Patch(path string, h HandlerFunc, mws ...Middleware) {
	r.Handle("PATCH", path, h, mws...)
}
func (r *Router) Delete(path string, h HandlerFunc, mws ...Middleware) {
	r.Handle("DELETE", path, h, mws...)
}

// Resource registers the five CRUD routes for name (e.g. "posts").
func (r *Router) Resource(name string, h ResourceHandler, mws ...Middleware) {
	base := "/" + strings.Trim(name, "/")
	r.Get(base, h.Index, mws...)
	r.Post(base, h.Store, mws...)
	r.Get(base+"/{id}", h.Show, mws...)
	r.Put(base+"/{id}", h.Update, mws...)
	r.Patch(base+"/{id}", h.Update, mws...)
	r.Delete(base+"/{id}", h.Destroy, mws...)
}

// Handle registers a handler for a method and path. Paths use net/http
// patterns: /posts/{id}.
func (r *Router) Handle(method, path string, h HandlerFunc, mws ...Middleware) {
	full := joinPath(r.prefix, path)
	all := append(append([]Middleware{}, r.mws...), mws...)
	for i := len(all) - 1; i >= 0; i-- {
		h = all[i](h)
	}
	errs := r.errs
	r.mux.HandleFunc(method+" "+full, func(w http.ResponseWriter, req *http.Request) {
		c := &Ctx{W: w, R: req}
		if err := h(c); err != nil {
			errs(c, err)
		}
	})
	*r.routes = append(*r.routes, Route{Method: method, Path: full})
}

// Routes lists every registered route, sorted by path.
func (r *Router) Routes() []Route {
	out := append([]Route{}, *r.routes...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// ServeHTTP serves the routes; unknown routes get a JSON 404.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if _, pattern := r.mux.Handler(req); pattern == "" {
		writeJSON(w, http.StatusNotFound, envelope{Status: "Error", Message: "Route not found."})
		return
	}
	r.mux.ServeHTTP(w, req)
}

func joinPath(a, b string) string {
	p := strings.TrimRight(a, "/") + "/" + strings.TrimLeft(b, "/")
	if p != "/" {
		p = strings.TrimRight(p, "/")
	}
	return p
}
