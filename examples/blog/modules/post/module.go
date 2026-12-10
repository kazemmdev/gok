package post

import (
	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/web"
)

// Module plugs posts into the app (listed in modules/modules.go).
// To protect the routes, add middleware, e.g.
// Middleware: []web.Middleware{web.APIKey(os.Getenv("API_KEY"))}.
var Module = gok.Module{
	Name:   "post",
	Routes: Routes,
}

// Routes registers the endpoints under the API prefix:
// GET/POST /posts, GET/PUT/PATCH/DELETE /posts/{id}, POST /posts/{id}/publish.
func Routes(r *web.Router) {
	r.Resource("posts", Handler{})
	r.Post("/posts/{id}/publish", Handler{}.Publish)
}
