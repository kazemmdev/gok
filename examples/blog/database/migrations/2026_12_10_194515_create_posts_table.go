package migrations

import (
	"context"

	"github.com/kazemmdev/gok/migrate"
	"github.com/kazemmdev/gok/schema"
)

var createPostsTable = migrate.Migration{
	Name: "2026_12_10_194515_create_posts_table",
	Up: func(ctx context.Context) error {
		return schema.Create(ctx, "posts", func(t *schema.Blueprint) {
			t.ID()
			t.UUID("uuid").Unique()
			t.ForeignID("category_id").Constrained().CascadeOnDelete()
			t.String("title")
			t.Text("body").Nullable()
			t.String("status", 20).Default("draft")
			t.Timestamp("published_at").Nullable()
			t.Timestamps()
		})
	},
	Down: func(ctx context.Context) error {
		return schema.DropIfExists(ctx, "posts")
	},
}
