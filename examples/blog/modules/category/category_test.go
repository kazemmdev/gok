package category_test

import (
	"testing"

	"example.com/blog/bootstrap"
	"github.com/kazemmdev/gok/goktest"
)

func body() map[string]any {
	return map[string]any{
		"name": "Sample name",
	}
}

func TestCategoryCRUD(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	base := "/api/v1/categories"

	created := app.Post(base, body()).AssertStatus(201).Payload()
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("no id in %v", created)
	}

	app.Get(base + "/" + id).AssertStatus(200)
	list := app.Get(base).AssertStatus(200).Payload()
	if data, _ := list["data"].([]any); len(data) != 1 {
		t.Fatalf("list = %v", list)
	}
	app.Put(base+"/"+id, body()).AssertStatus(200)
	app.Delete(base + "/" + id).AssertStatus(200)
	app.Get(base + "/" + id).AssertStatus(404)
}

func TestCategoryValidation(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	errs := app.Post("/api/v1/categories", map[string]any{}).AssertStatus(422).Errors()
	if errs["name"] == nil {
		t.Fatalf("want an error for name, got %v", errs)
	}
}
