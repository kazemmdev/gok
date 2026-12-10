package post_test

import (
	"testing"

	"example.com/blog/bootstrap"
	"example.com/blog/modules/category"
	"github.com/kazemmdev/gok/goktest"
	"github.com/kazemmdev/gok/orm"
)

// newApp returns a test app with one category and a post body pointing at it.
func newApp(t *testing.T) (*goktest.App, func() map[string]any) {
	app := goktest.New(t, bootstrap.App())
	c := category.Category{Name: "News"}
	if err := orm.Create(app.Ctx(), &c); err != nil {
		t.Fatal(err)
	}
	return app, func() map[string]any {
		b := body()
		b["category_id"] = c.ID
		return b
	}
}

func body() map[string]any {
	return map[string]any{
		"title":        "Sample title",
		"body":         "Some text.",
		"status":       "Sample status",
		"published_at": "2026-01-02T15:04:05Z",
	}
}

func TestPostCRUD(t *testing.T) {
	app, body := newApp(t)
	base := "/api/v1/posts"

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

func TestPostValidation(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	errs := app.Post("/api/v1/posts", map[string]any{}).AssertStatus(422).Errors()
	if errs["category_id"] == nil {
		t.Fatalf("want an error for category_id, got %v", errs)
	}
}

func TestPublishPost(t *testing.T) {
	app, body := newApp(t)
	in := body()
	delete(in, "status") // the default, draft
	id := app.Post("/api/v1/posts", in).AssertStatus(201).Payload()["id"].(string)

	res := app.Post("/api/v1/posts/"+id+"/publish", nil).AssertStatus(200).Payload()
	if res["status"] != "published" || res["published_at"] == nil {
		t.Fatalf("not published: %v", res)
	}
	app.Post("/api/v1/posts/"+id+"/publish", nil).AssertStatus(409)
}
