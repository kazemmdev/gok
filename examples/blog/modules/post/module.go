package post

import (
	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/web"
)

// Module plugs posts into the app (listed in modules/modules.go).
// To let only logged-in users in, import gok/auth and add
// Middleware: []web.Middleware{auth.Required()}.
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
