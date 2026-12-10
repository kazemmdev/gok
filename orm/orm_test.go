package orm_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kazemmdev/gok/internal/testdb"
	"github.com/kazemmdev/gok/orm"
	"github.com/kazemmdev/gok/schema"
)

type Post struct {
	orm.Model
	Title       string          `db:"title"`
	Body        *string         `db:"body"`
	Views       int             `db:"views"`
	Published   bool            `db:"published"`
	Price       float64         `db:"price"`
	PublishedAt *time.Time      `db:"published_at"`
	Meta        json.RawMessage `db:"meta"`
}

func migrate(t *testing.T, ctx context.Context) {
	err := schema.Create(ctx, "posts", func(t *schema.Blueprint) {
		t.ID()
		t.UUID("uuid").Unique()
		t.String("title")
		t.Text("body").Nullable()
		t.Integer("views").Default(0)
		t.Boolean("published").Default(false)
		t.Decimal("price")
		t.Timestamp("published_at").Nullable()
		t.JSON("meta").Nullable()
		t.Timestamps()
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCRUD(t *testing.T) {
	testdb.Each(t, func(t *testing.T, ctx context.Context) {
		migrate(t, ctx)
		body := "hello"
		now := time.Now().UTC().Truncate(time.Second)
		p := Post{Title: "First", Body: &body, Views: 3, Published: true, Price: 9.5, PublishedAt: &now, Meta: json.RawMessage(`{"a":1}`)}
		if err := orm.Create(ctx, &p); err != nil {
			t.Fatal(err)
		}
		if p.ID == 0 || p.UUID == "" || p.CreatedAt.IsZero() {
			t.Fatalf("defaults not set: %+v", p.Model)
		}
		got, err := orm.FindBy[Post](ctx, "uuid", p.UUID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != "First" || *got.Body != "hello" || !got.Published || got.Price != 9.5 || !got.PublishedAt.Equal(now) || !sameJSON(got.Meta, `{"a":1}`) {
			t.Fatalf("round trip mismatch: %+v", got)
		}
		got.Title = "Changed"
		got.Body = nil
		if err := orm.Save(ctx, got); err != nil {
			t.Fatal(err)
		}
		again, _ := orm.Find[Post](ctx, p.ID)
		if again.Title != "Changed" || again.Body != nil {
			t.Fatalf("save failed: %+v", again)
		}
		if err := orm.Delete(ctx, again); err != nil {
			t.Fatal(err)
		}
		if _, err := orm.Find[Post](ctx, p.ID); !errors.Is(err, orm.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
}

func TestQueries(t *testing.T) {
	testdb.Each(t, func(t *testing.T, ctx context.Context) {
		migrate(t, ctx)
		for i, title := range []string{"apple", "banana", "cherry", "date", "elderberry"} {
			p := Post{Title: title, Views: i * 10, Published: i%2 == 0}
			if err := orm.Create(ctx, &p); err != nil {
				t.Fatal(err)
			}
		}
		n, _ := orm.Query[Post](ctx).Where("published", true).Count()
		if n != 3 {
			t.Fatalf("count published = %d", n)
		}
		items, _ := orm.Query[Post](ctx).Where("views", ">=", 20).OrderBy("views", "desc").Get()
		if len(items) != 3 || items[0].Title != "elderberry" {
			t.Fatalf("where/order: %+v", items)
		}
		items, _ = orm.Query[Post](ctx).WhereIn("title", []string{"apple", "date"}).Get()
		if len(items) != 2 {
			t.Fatalf("whereIn: %d", len(items))
		}
		items, _ = orm.Query[Post](ctx).Search("an", "title").Get()
		if len(items) != 1 || items[0].Title != "banana" {
			t.Fatalf("search: %+v", items)
		}
		page, err := orm.Query[Post](ctx).OrderBy("id").Paginate(2, 2)
		if err != nil {
			t.Fatal(err)
		}
		if page.Meta.Total != 5 || page.Meta.LastPage != 3 || len(page.Data) != 2 || page.Data[0].Title != "cherry" {
			t.Fatalf("paginate: %+v", page.Meta)
		}
		upd, _ := orm.Query[Post](ctx).Where("published", false).Update(map[string]any{"views": 99})
		if upd != 2 {
			t.Fatalf("update affected %d", upd)
		}
		err = orm.Transaction(ctx, func(ctx context.Context) error {
			p := Post{Title: "rolled back"}
			if err := orm.Create(ctx, &p); err != nil {
				return err
			}
			return errors.New("boom")
		})
		if err == nil {
			t.Fatal("want error")
		}
		if ok, _ := orm.Query[Post](ctx).Where("title", "rolled back").Exists(); ok {
			t.Fatal("transaction was not rolled back")
		}
	})
}

func sameJSON(a json.RawMessage, b string) bool {
	var x, y any
	_ = json.Unmarshal(a, &x)
	_ = json.Unmarshal([]byte(b), &y)
	xb, _ := json.Marshal(x)
	yb, _ := json.Marshal(y)
	return string(xb) == string(yb)
}
