# Testing

`goktest` builds your app on a fresh **in-memory SQLite** database with every
migration applied. Each test gets its own database.

```go
func TestPublish(t *testing.T) {
	app := goktest.New(t, bootstrap.App())

	id := app.Post("/api/v1/posts", map[string]any{"title": "Hi"}).
		AssertStatus(201).Payload()["id"].(string)

	app.Post("/api/v1/posts/"+id+"/publish", nil).AssertStatus(200)
	app.Post("/api/v1/posts/"+id+"/publish", nil).AssertStatus(409)
}
```

| Helper                                                                                   |                                        |
| ---------------------------------------------------------------------------------------- | -------------------------------------- |
| `app.Get/Post/Put/Delete(path[, body])`, `app.Do(method, path, body)`                    | send a request                         |
| `app.Headers["X-API-Key"] = "k"`                                                         | headers on every request               |
| `goktest.New(t, opts, map[string]string{"API_KEY": "k"})`                                | set env values                         |
| `app.ActingAs(userUUID)`                                                                 | send requests as a logged-in user      |
| `app.Ctx()`                                                                              | a context for calling actions directly |
| `res.AssertStatus(201)`, `res.Payload()`, `res.Errors()`, `res.Decode(&v)`, `res.JSON()` | read the response                      |

`gok make:module` writes a CRUD test and a validation test for each module.

### Test first

To write a module's tests before the code, put them in
`modules/<name>/<name>_test.go` and run `go test ./modules/<name>/...` to see them
fail. Then generate the rest of the module without a test, so yours is kept:

```bash
gok make:model Post title:string body:text:nullable -m -c
```

This writes the model, DTO, actions, handler and migration and registers the
module and the migration. The Claude Code setup (`gok new --ai`) works this way
on every `/task`; see [AI setup](12-ai-setup.md).

`goktest` replaces every connection with in-memory SQLite, whatever driver
`config/database.go` gives it. To run the suite against MySQL or Postgres, build
the app with `gok.NewWithConfig` and a config pointing at a test database. The
framework's own suite does this when `GOK_TEST_MYSQL_URL` or `GOK_TEST_PGSQL_URL` is set.
