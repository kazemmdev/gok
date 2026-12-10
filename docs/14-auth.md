# Users and authentication

`gok new` gives a service a **user module** (skip it with `--no-auth`). Add it to
an existing service with:

```bash
gok make:auth && gok migrate
```

| Route | Body | Answer |
|---|---|---|
| `POST /api/v1/auth/register` | `name`, `email`, `password` (8 to 128 characters) | 201 `{token, expires_at, user}` |
| `POST /api/v1/auth/login` | `email`, `password` | 200 `{token, expires_at, user}` |
| `GET /api/v1/auth/me` | none; needs a token | 200, the user |

```bash
curl -X POST localhost:8080/api/v1/auth/register \
  -d '{"name":"Ada","email":"ada@example.com","password":"long enough"}'
curl localhost:8080/api/v1/auth/me -H "Authorization: Bearer <token>"
```

The code in `modules/user` is yours to change. The tokens and password hashing it
uses are in the shared package `gok/auth`, so every module and service has them.

## Protecting routes

```go
import "github.com/kazemmdev/gok/auth"

var Module = gok.Module{
	Name:       "post",
	Routes:     Routes,
	Middleware: []web.Middleware{auth.Required()}, // the whole module
}

r.Post("/posts", Handler{}.Store, auth.Required()) // or one route
```

Without a valid token the answer is 401. Past it, `auth.ID(ctx)` in an action is
the caller's public id (`users.uuid`). A module needs only that id, so it does not
import the user module.

## Several services

Let one service own the users. Create the others with `--no-auth`, give them all
the same `JWT_SECRET`, and use `auth.Required()` in each: they check tokens
themselves, without calling the users service.

Any service that has the secret can also issue tokens, so share it only between
services you trust equally.

## Settings

| Key | Default | Meaning |
|---|---|---|
| `JWT_SECRET` | `APP_KEY` | signs the tokens; at least 32 characters, otherwise protected routes and login fail |
| `JWT_TTL` | `60` | token lifetime in minutes |

## Testing

```go
app.ActingAs(userUUID)                    // every following request carries a token
app.Get("/api/v1/posts").AssertStatus(200)
```

## What it does and doesn't do

Tokens are HS256 JWTs; passwords are salted PBKDF2-SHA256 hashes. Not included:
refresh tokens, logout (a token works until it expires, so keep `JWT_TTL` short),
roles, email verification, password reset, and rate limiting. Put a rate limit in
front of `/auth/*` before exposing it to the internet.
