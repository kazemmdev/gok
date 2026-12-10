package migrations

import (
	"context"

	"github.com/kazemmdev/gok/migrate"
	"github.com/kazemmdev/gok/schema"
)

var createUsersTable = migrate.Migration{
	Name: "2026_12_10_204103_create_users_table",
	Up: func(ctx context.Context) error {
		return schema.Create(ctx, "users", func(t *schema.Blueprint) {
			t.ID()
			t.UUID("uuid").Unique()
			t.String("name")
			t.String("email").Unique()
			t.String("password")
			t.Timestamps()
		})
	},
	Down: func(ctx context.Context) error {
		return schema.DropIfExists(ctx, "users")
	},
}
