package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/kazemmdev/gok/apperr"
	"github.com/kazemmdev/gok/orm"
	"github.com/kazemmdev/gok/validate"
)

// MaxBodyBytes caps JSON request bodies (1 MiB).
var MaxBodyBytes int64 = 1 << 20

// Debug adds the real error text to 500 responses. The app sets it from APP_DEBUG.
var Debug = false

// Ctx is one request.
type Ctx struct {
	W http.ResponseWriter
	R *http.Request
}

// Context is the request context; pass it to actions (it carries the database).
func (c *Ctx) Context() context.Context { return c.R.Context() }

// Param returns a path parameter: /posts/{id} -> Param("id").
func (c *Ctx) Param(name string) string { return c.R.PathValue(name) }

// Query returns a query-string value.
func (c *Ctx) Query(name string) string { return c.R.URL.Query().Get(name) }

// QueryInt returns a query-string integer or def.
func (c *Ctx) QueryInt(name string, def int) int {
	n, err := strconv.Atoi(c.Query(name))
	if err != nil {
		return def
	}
	return n
}

// Header returns a request header.
func (c *Ctx) Header(name string) string { return c.R.Header.Get(name) }

// Bind decodes the JSON body into dst and validates it.
// It returns a 400 for bad JSON and a 422 for failed validation.
func (c *Ctx) Bind(dst any) error {
	body := http.MaxBytesReader(c.W, c.R.Body, MaxBodyBytes)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return apperr.BadRequest("Request body is empty.")
		}
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return apperr.New(http.StatusRequestEntityTooLarge, "Request body is too large.")
		}
		return apperr.BadRequest("Invalid JSON: " + strings.TrimPrefix(err.Error(), "json: "))
	}
	return validate.Struct(dst)
}

type envelope struct {
	Status  string            `json:"status"`
	Payload any               `json:"payload,omitempty"`
	Message string            `json:"message,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// Success writes {"status":"Success","payload":data} with 200 (or the given code).
func (c *Ctx) Success(data any, code ...int) error {
	status := http.StatusOK
	if len(code) > 0 {
		status = code[0]
	}
	return writeJSON(c.W, status, envelope{Status: "Success", Payload: data})
}

// Created writes a 201 success.
func (c *Ctx) Created(data any) error { return c.Success(data, http.StatusCreated) }

// Message writes {"status":"Success","message":msg}.
func (c *Ctx) Message(msg string) error {
	return writeJSON(c.W, http.StatusOK, envelope{Status: "Success", Message: msg})
}

// Error writes {"status":"Error","message":msg,"errors":fields}.
func (c *Ctx) Error(status int, msg string, fields map[string]string) error {
	return writeJSON(c.W, status, envelope{Status: "Error", Message: msg, Errors: fields})
}

// JSON writes any value as-is, without the envelope.
func (c *Ctx) JSON(status int, v any) error { return writeJSON(c.W, status, v) }

// RenderError is the default error renderer:
// apperr.Error -> its status; orm.ErrNotFound -> 404; anything else -> 500 (logged).
func RenderError(c *Ctx, err error) {
	if e, ok := apperr.As(err); ok {
		if e.Status >= 500 {
			slog.Error("request failed", "method", c.R.Method, "path", c.R.URL.Path, "error", err)
		}
		_ = c.Error(e.Status, e.Message, e.Fields)
		return
	}
	if errors.Is(err, orm.ErrNotFound) {
		_ = c.Error(http.StatusNotFound, "Resource not found.", nil)
		return
	}
	slog.Error("request failed", "method", c.R.Method, "path", c.R.URL.Path, "error", err)
	msg := "Server error."
	if Debug {
		msg = err.Error()
	}
	_ = c.Error(http.StatusInternalServerError, msg, nil)
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}
