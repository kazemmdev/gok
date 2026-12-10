package category

import (
	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/web"
)

// Module plugs categories into the app (listed in modules/modules.go).
// To let only logged-in users in, import gok/auth and add
// Middleware: []web.Middleware{auth.Required()}.
var Module = gok.Module{
	Name:   "category",
	Routes: Routes,
}

// Routes registers the endpoints under the API prefix:
// GET/POST /categories, GET/PUT/PATCH/DELETE /categories/{id}.
func Routes(r *web.Router) {
	r.Resource("categories", Handler{})
}
