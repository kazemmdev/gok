// Package auth is gok's shared authentication: signed JWT bearer tokens and
// password hashing, on the standard library only.
//
//	token, err := auth.Issue(ctx, user.UUID)        // at login
//	r.Get("/me", h.Me, auth.Required())             // protect a route
//	id := auth.ID(ctx)                              // who is calling
//
// Tokens are signed with JWT_SECRET (APP_KEY when unset). Services that share
// a JWT_SECRET accept each other's tokens, so one service can own the users
// and the others only use Required.
package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kazemmdev/gok/apperr"
	"github.com/kazemmdev/gok/config"
	"github.com/kazemmdev/gok/web"
)

// ErrUnauthenticated is the 401 for a missing, invalid or expired token.
var ErrUnauthenticated = apperr.Unauthorized("Unauthenticated.")

// Token is a signed token and when it stops working.
type Token struct {
	Value     string
	ExpiresAt time.Time
}

type idKey struct{}

// Issue signs a token for subject (the user's public id), valid for JWT_TTL minutes.
func Issue(ctx context.Context, subject string) (Token, error) {
	secret, err := secretFrom(ctx)
	if err != nil {
		return Token{}, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(config.From(ctx).Auth.TTL)
	value, err := Sign(Claims{Subject: subject, IssuedAt: now.Unix(), ExpiresAt: exp.Unix()}, secret)
	return Token{Value: value, ExpiresAt: exp}, err
}

// Required only lets requests through that carry a valid
// "Authorization: Bearer <token>". Handlers read the caller with ID.
func Required() web.Middleware {
	return func(next web.HandlerFunc) web.HandlerFunc {
		return func(c *web.Ctx) error {
			secret, err := secretFrom(c.Context())
			if err != nil {
				return err // misconfigured: fail closed, and say so in the log
			}
			scheme, token, _ := strings.Cut(c.Header("Authorization"), " ")
			if !strings.EqualFold(scheme, "Bearer") {
				return ErrUnauthenticated
			}
			claims, err := Parse(strings.TrimSpace(token), secret, time.Now())
			if err != nil {
				return ErrUnauthenticated.Wrap(err)
			}
			c.R = c.R.WithContext(context.WithValue(c.Context(), idKey{}, claims.Subject))
			return next(c)
		}
	}
}

// ID is the caller's public id (the token's subject), or "" outside Required.
func ID(ctx context.Context) string {
	id, _ := ctx.Value(idKey{}).(string)
	return id
}

const minSecret = 32

func secretFrom(ctx context.Context) (string, error) {
	cfg := config.From(ctx)
	if cfg == nil {
		return "", errors.New("auth: no config in the context (use app.Context)")
	}
	if len(cfg.Auth.Secret) < minSecret {
		return "", errors.New("auth: JWT_SECRET (or APP_KEY) must be at least 32 characters; run `gok key:generate`")
	}
	return cfg.Auth.Secret, nil
}
