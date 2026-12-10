# HTTP: routing and responses

gok serves JSON only. Routes are registered in each module's `module.go`, under `API_PREFIX`.

```go
var Module = gok.Module{
	Name:       "post",
	Routes:     Routes,
	Middleware: []web.Middleware{web.APIKeyFromEnv("API_KEY")}, // optional
}

func Routes(r *web.Router) {
	r.Resource("posts", Handler{})                 // the five CRUD routes
	r.Post("/posts/{id}/publish", Handler{}.Publish)
	r.Group("/admin", func(r *web.Router) {
		r.Get("/stats", Handler{}.Stats)
	}, middleware.RequireAdmin())
}
```

Paths use net/http patterns (`{id}`, `{path...}`). `gok route:list` prints them all.
`GET /up` is the health check.

## Handlers

```go
func (Handler) Publish(c *web.Ctx) error {
	res, err := PublishPost(c.Context(), c.Param("id"))
	if err != nil {
		return err            // rendered with the right status
	}
	return c.Success(res)
}
```

| Request | Response |
|---|---|
| `c.Param("id")`, `c.Query("q")`, `c.QueryInt("page", 1)`, `c.Header("X")` | `c.Success(v)` → 200 `{status, payload}` |
| `c.Bind(&in)`: JSON decode (1 MiB, unknown fields rejected) + validate | `c.Created(v)` → 201 |
| `c.Context()`: pass it to actions; it carries the database | `c.Message("done")`, `c.Error(code, msg, fields)`, `c.JSON(code, any)` |

## Middleware

A middleware wraps a `web.HandlerFunc`. Built in:
- `auth.Required()`: a logged-in user, by JWT. See [auth](14-auth.md).
- `web.APIKeyFromEnv("API_KEY")`, or `web.APIKey(key)` for a key you already have: `X-API-Key` or `Authorization: Bearer`. It fails closed when the key is empty.
- Always on: `Recover`, `Logger`, `CORS` (from `CORS_ORIGINS`).

Middleware runs in this order: app-wide (`Options.Middleware`), then module, then group, then route.
