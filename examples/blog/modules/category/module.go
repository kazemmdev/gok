package category

import (
	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/web"
)

// Module plugs categories into the app (listed in modules/modules.go).
// To protect the routes, add middleware, e.g.
// Middleware: []web.Middleware{web.APIKey(os.Getenv("API_KEY"))}.
var Module = gok.Module{
	Name:   "category",
	Routes: Routes,
}

// Routes registers the endpoints under the API prefix:
// GET/POST /categories, GET/PUT/PATCH/DELETE /categories/{id}.
func Routes(r *web.Router) {
	r.Resource("categories", Handler{})
}
