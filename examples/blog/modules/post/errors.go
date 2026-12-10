package post

import "github.com/kazemmdev/gok/apperr"

// Errors this module returns. The HTTP layer renders each with its status.
var (
	ErrPostNotFound         = apperr.NotFound("post not found.")
	ErrPostAlreadyPublished = apperr.Conflict("post is already published.")
)
