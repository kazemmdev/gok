package user

import (
	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/auth"
	"github.com/kazemmdev/gok/web"
)

// Module plugs users and login into the app (listed in modules/modules.go).
// Other modules protect their routes with auth.Required() and read the
// caller's id with auth.ID(ctx); they don't need to import this package.
var Module = gok.Module{
	Name:   "user",
	Routes: Routes,
}

// Routes registers the endpoints under the API prefix:
// POST /auth/register, POST /auth/login, GET /auth/me.
func Routes(r *web.Router) {
	r.Post("/auth/register", Handler{}.Register)
	r.Post("/auth/login", Handler{}.Login)
	r.Get("/auth/me", Handler{}.Me, auth.Required())
}
