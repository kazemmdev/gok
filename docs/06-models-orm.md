# Models and the orm

A model is a plain struct. Embed `orm.Model` to get `id`, `uuid`, `created_at` and
`updated_at`. Columns come from `db` tags, or from the snake_case field name when
there is no tag.

```go
type Post struct {
	orm.Model
	Title       string     `db:"title"`
	Body        *string    `db:"body"`         // pointer = nullable
	PublishedAt *time.Time `db:"published_at"`
}
```

The table is the snake_case plural of the type (`BlogPost` → `blog_posts`). To use a
different table, add `TableName() string`. To use another connection, add `Connection() string`.

## Reading

```go
p, err := orm.Find[Post](ctx, 42)                 // by id
p, err := orm.FindBy[Post](ctx, "uuid", id)        // orm.ErrNotFound when missing
posts, err := orm.All[Post](ctx)

orm.Query[Post](ctx).
	Where("status", "published").                  // =
	Where("views", ">", 100).                      // = != <> < > <= >= like "not like"
	OrWhere("featured", true).
	WhereIn("category_id", ids).
	WhereNull("deleted_at").
	WhereRaw("length(title) > ?", 3).
	Search(term, "title", "body").                 // LIKE %term% on any column
	OrderBy("title", "asc").Latest().              // Latest / Oldest by created_at
	Limit(10).Offset(20).
	Get()                                          // or First, Count, Exists

page, err := orm.Query[Post](ctx).Latest().Paginate(page, perPage)   // *orm.Page[Post]
res := orm.MapPage(page, NewPostResource)                            // page of resources
```

A page is serialised as `{"data": [...], "meta": {"current_page", "per_page", "total", "last_page"}}`.

## Writing

```go
orm.Create(ctx, &p)   // fills id, uuid, created_at, updated_at
orm.Save(ctx, &p)     // writes every column, bumps updated_at
orm.Delete(ctx, &p)
orm.Query[Post](ctx).Where("status", "draft").Update(map[string]any{"status": "archived"})
orm.Query[Post](ctx).Where("views", 0).Delete()
```

Use `orm.Ptr("x")` to fill a nullable field.

## What it deliberately does not do

It has no relations loading, no hooks and no soft deletes. To get related rows, load
them with a second query (`WhereIn` with the parent ids) inside an action. That keeps
every query visible in one place.
