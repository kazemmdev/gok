package category

import "github.com/kazemmdev/gok/apperr"

// Errors this module returns. The HTTP layer renders each with its status.
var (
	ErrCategoryNotFound = apperr.NotFound("category not found.")
)
