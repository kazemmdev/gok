package auth_test

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/auth"
	"github.com/kazemmdev/gok/goktest"
	"github.com/kazemmdev/gok/web"
)

const secret = "a-test-secret-of-at-least-32-chars!"

func TestJWT(t *testing.T) {
	now := time.Now()
	claims := auth.Claims{Subject: "u1", IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Minute).Unix()}
	token, err := auth.Sign(claims, secret)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := auth.Parse(token, secret, now); err != nil || got != claims {
		t.Fatalf("got %+v, %v", got, err)
	}

	p := strings.Split(token, ".")
	none := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	forged := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"admin","exp":9999999999}`))
	noExp, _ := auth.Sign(auth.Claims{Subject: "u1"}, secret)
	noSub, _ := auth.Sign(auth.Claims{ExpiresAt: claims.ExpiresAt}, secret)
	for name, bad := range map[string]string{
		"empty":        "",
		"garbage":      "a.b.c",
		"alg none":     none + "." + p[1] + ".",
		"new payload":  p[0] + "." + forged + "." + p[2],
		"no signature": p[0] + "." + p[1] + ".",
		"no exp":       noExp,
		"no sub":       noSub,
	} {
		if _, err := auth.Parse(bad, secret, now); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := auth.Parse(token, secret+"x", now); err == nil {
		t.Error("wrong secret accepted")
	}
	if _, err := auth.Parse(token, secret, now.Add(time.Minute)); err == nil {
		t.Error("expired token accepted")
	}
}

// A token made by another implementation (Python's hmac), with other key order and claims.
func TestJWTFromElsewhere(t *testing.T) {
	const token = "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJleHAiOjk5OTk5OTk5OTksImlzcyI6Im90aGVyIiwic3ViIjoidTEifQ.gAabBHucytSyL_fyuUNPCAs5Q_Htiub0vA1iFnMHH6w"
	if got, err := auth.Parse(token, secret, time.Now()); err != nil || got.Subject != "u1" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestPassword(t *testing.T) {
	hash, err := auth.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	again, _ := auth.HashPassword("correct horse")
	if hash == again {
		t.Error("hashes are not salted")
	}
	if !auth.CheckPassword(hash, "correct horse") {
		t.Error("right password rejected")
	}
	for _, h := range []string{hash, "", "plain", "pbkdf2-sha256$1$$", "pbkdf2-sha256$-1$AAAA$AAAA"} {
		if auth.CheckPassword(h, "wrong") || (h != hash && auth.CheckPassword(h, "")) {
			t.Errorf("wrong password accepted for %q", h)
		}
	}
}

func options() gok.Options {
	return gok.Options{Routes: func(r *web.Router) {
		r.Get("/me", func(c *web.Ctx) error { return c.Success(map[string]string{"id": auth.ID(c.Context())}) }, auth.Required())
	}}
}

func TestRequired(t *testing.T) {
	app := goktest.New(t, options())
	app.Get("/api/v1/me").AssertStatus(401)
	for _, h := range []string{"Bearer", "Bearer nope", "Basic abc"} {
		app.Headers["Authorization"] = h
		app.Get("/api/v1/me").AssertStatus(401)
	}
	app.ActingAs("user-1")
	if id := app.Get("/api/v1/me").AssertStatus(200).Payload()["id"]; id != "user-1" {
		t.Fatalf("id = %v", id)
	}
}

func TestServicesShareTokens(t *testing.T) {
	users := goktest.New(t, options(), map[string]string{"JWT_SECRET": secret})
	billing := goktest.New(t, options(), map[string]string{"JWT_SECRET": secret, "APP_KEY": "another-app-key-that-is-long-enough"})
	other := goktest.New(t, options(), map[string]string{"JWT_SECRET": secret + "x"})
	token, err := auth.Issue(users.Ctx(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	for app, want := range map[*goktest.App]int{users: 200, billing: 200, other: 401} {
		app.Headers["Authorization"] = "Bearer " + token.Value
		app.Get("/api/v1/me").AssertStatus(want)
	}
}

func TestMissingSecretFailsClosed(t *testing.T) {
	app := goktest.New(t, options(), map[string]string{"APP_KEY": "short"})
	if _, err := auth.Issue(app.Ctx(), "user-1"); err == nil {
		t.Error("issued a token with a weak secret")
	}
	app.Headers["Authorization"] = "Bearer x.y.z"
	app.Get("/api/v1/me").AssertStatus(500)
}
