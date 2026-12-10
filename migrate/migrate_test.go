package migrate_test

import (
	"context"
	"testing"

	"github.com/kazemmdev/gok/db"
	"github.com/kazemmdev/gok/internal/testdb"
	"github.com/kazemmdev/gok/migrate"
	"github.com/kazemmdev/gok/schema"
)

func table(name, table string) migrate.Migration {
	return migrate.Migration{
		Name: name,
		Up: func(ctx context.Context) error {
			return schema.Create(ctx, table, func(t *schema.Blueprint) { t.ID(); t.String("name") })
		},
		Down: func(ctx context.Context) error { return schema.DropIfExists(ctx, table) },
	}
}

func has(t *testing.T, ctx context.Context, name string) bool {
	ok, err := schema.HasTable(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func TestMigrateRollbackFresh(t *testing.T) {
	testdb.Each(t, func(t *testing.T, ctx context.Context) {
		m := &migrate.Migrator{DB: db.ManagerFrom(ctx), Migrations: []migrate.Migration{table("2026_01_01_000001_create_a", "a")}}
		if err := m.Migrate(ctx, ""); err != nil {
			t.Fatal(err)
		}
		m.Migrations = append(m.Migrations, table("2026_01_02_000001_create_b", "b"))
		if err := m.Migrate(ctx, ""); err != nil {
			t.Fatal(err)
		}
		st, _ := m.Status(ctx, "")
		if len(st) != 2 || st[0].Batch != 1 || st[1].Batch != 2 {
			t.Fatalf("status: %+v", st)
		}
		if err := m.Rollback(ctx, "", 1); err != nil {
			t.Fatal(err)
		}
		if !has(t, ctx, "a") || has(t, ctx, "b") {
			t.Fatal("rollback should drop only b")
		}
		if err := m.Fresh(ctx, ""); err != nil {
			t.Fatal(err)
		}
		if !has(t, ctx, "a") || !has(t, ctx, "b") {
			t.Fatal("fresh should recreate both")
		}
		if err := m.Reset(ctx, ""); err != nil {
			t.Fatal(err)
		}
		if has(t, ctx, "a") || has(t, ctx, "b") {
			t.Fatal("reset should drop both")
		}
	})
}

func TestFailedMigrationRollsBack(t *testing.T) {
	testdb.Each(t, func(t *testing.T, ctx context.Context) {
		if c, _ := db.Current(ctx); c.Dialect == db.MySQL {
			t.Skip("MySQL DDL is not transactional")
		}
		bad := migrate.Migration{
			Name: "2026_01_01_000001_bad",
			Up: func(ctx context.Context) error {
				if err := schema.Create(ctx, "half", func(t *schema.Blueprint) { t.ID() }); err != nil {
					return err
				}
				return schema.Exec(ctx, "this is not sql")
			},
			Down: func(ctx context.Context) error { return nil },
		}
		m := &migrate.Migrator{DB: db.ManagerFrom(ctx), Migrations: []migrate.Migration{bad}}
		if err := m.Migrate(ctx, ""); err == nil {
			t.Fatal("want error")
		}
		if has(t, ctx, "half") {
			t.Fatal("failed migration left a table behind")
		}
	})
}

func TestDropIndexedColumn(t *testing.T) {
	testdb.Each(t, func(t *testing.T, ctx context.Context) {
		if err := schema.Create(ctx, "items", func(t *schema.Blueprint) { t.ID() }); err != nil {
			t.Fatal(err)
		}
		if err := schema.Alter(ctx, "items", func(t *schema.Blueprint) { t.String("slug").Nullable().Unique() }); err != nil {
			t.Fatal(err)
		}
		if err := schema.Alter(ctx, "items", func(t *schema.Blueprint) { t.DropColumn("slug") }); err != nil {
			t.Fatal(err)
		}
	})
}
