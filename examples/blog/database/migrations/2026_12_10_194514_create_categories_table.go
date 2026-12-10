package migrations

import (
	"context"

	"github.com/kazemmdev/gok/migrate"
	"github.com/kazemmdev/gok/schema"
)

var createCategoriesTable = migrate.Migration{
	Name: "2026_12_10_194514_create_categories_table",
	Up: func(ctx context.Context) error {
		return schema.Create(ctx, "categories", func(t *schema.Blueprint) {
			t.ID()
			t.UUID("uuid").Unique()
			t.String("name").Unique()
			t.Timestamps()
		})
	},
	Down: func(ctx context.Context) error {
		return schema.DropIfExists(ctx, "categories")
	},
}
