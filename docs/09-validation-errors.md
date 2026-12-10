# Validation and errors

## Validation

Put `validate` tags on the module's `Input` (go-playground/validator rules).
`c.Bind` runs them and returns a 422 with one message per field, keyed by its JSON name:

```go
type PostInput struct {
	Title  string  `json:"title" validate:"required,max=255"`
	Email  string  `json:"email" validate:"omitempty,email"`
	Status *string `json:"status" validate:"omitempty,oneof=draft published"`
}
```

```json
{"status": "Error", "message": "The given data was invalid.", "errors": {"title": "is required"}}
```

Custom rules: `validate.Engine().RegisterValidation("slug", fn)`.

## Errors

Actions **return** errors and never write responses. Declare a module's errors once in `errors.go`:

```go
var (
	ErrPostNotFound   = apperr.NotFound("post not found.")
	ErrAlreadyPublished = apperr.Conflict("post is already published.")
)
```

| Returned error | Response |
|---|---|
| `apperr.BadRequest/Unauthorized/Forbidden/NotFound/Conflict(msg)` | 400 / 401 / 403 / 404 / 409 |
| `apperr.Validation(map[string]string{...})` | 422 with `errors` |
| `apperr.New(status, msg)` | any status |
| `orm.ErrNotFound` (not mapped) | 404 "Resource not found." |
| anything else | 500 "Server error." (logged; text shown when `APP_DEBUG=true`) |

Use `err.Wrap(cause)` to keep the cause for logs without showing it to clients.
`errors.Is(err, ErrPostNotFound)` works after wrapping.
