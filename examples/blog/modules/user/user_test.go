package user_test

import (
	"testing"

	"example.com/blog/bootstrap"
	"github.com/kazemmdev/gok/goktest"
)

const base = "/api/v1/auth"

type m = map[string]any

func TestRegisterLoginMe(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	res := app.Post(base+"/register", m{"name": "Ada", "email": "Ada@Example.com", "password": "long enough"}).AssertStatus(201).Payload()
	user, _ := res["user"].(m)
	if user["email"] != "ada@example.com" || user["id"] == "" || user["password"] != nil {
		t.Fatalf("user = %v", user)
	}

	login := app.Post(base+"/login", m{"email": "ADA@example.com", "password": "long enough"}).AssertStatus(200).Payload()
	token, _ := login["token"].(string)
	app.Get(base + "/me").AssertStatus(401)
	app.Headers["Authorization"] = "Bearer " + token
	if me := app.Get(base + "/me").AssertStatus(200).Payload(); me["id"] != user["id"] {
		t.Fatalf("me = %v", me)
	}
}

func TestLoginFails(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	app.Post(base+"/register", m{"name": "Ada", "email": "ada@example.com", "password": "long enough"}).AssertStatus(201)
	app.Post(base+"/login", m{"email": "ada@example.com", "password": "wrong password"}).AssertStatus(401)
	app.Post(base+"/login", m{"email": "nobody@example.com", "password": "long enough"}).AssertStatus(401)
}

func TestRegisterValidation(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	errs := app.Post(base+"/register", m{"name": "Ada", "email": "nope", "password": "short"}).AssertStatus(422).Errors()
	if errs["email"] == nil || errs["password"] == nil {
		t.Fatalf("errors = %v", errs)
	}
	in := m{"name": "Ada", "email": "ada@example.com", "password": "long enough"}
	app.Post(base+"/register", in).AssertStatus(201)
	if errs := app.Post(base+"/register", in).AssertStatus(422).Errors(); errs["email"] == nil {
		t.Fatalf("errors = %v", errs)
	}
}

func TestTokenOfAMissingUser(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	app.ActingAs("6f1c2b1e-0000-4000-8000-000000000000").Get(base + "/me").AssertStatus(401)
}
