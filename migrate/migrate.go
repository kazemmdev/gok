// Package migrate runs versioned schema changes written in Go.
//
// A migration is a value with Up and Down functions. Migrations are listed in
// database/migrations/migrations.go (the generators keep that list up to date)
// and are compiled into the service binary.
package migrate

import (
	"context"
	"fmt"
	"io"
	"sort"

	"github.com/kazemmdev/gok/db"
	"github.com/kazemmdev/gok/schema"
)

// Migration is one schema change. Name must be unique and sortable; the
// generators use a timestamp prefix: 2026_12_11_093000_create_posts_table.
type Migration struct {
	Name       string
	Connection string // "" runs on the default connection
	Up         func(ctx context.Context) error
	Down       func(ctx context.Context) error
}

// Migrator applies and reverts migrations, tracking them per connection in a
// "migrations" table with batch numbers (like Laravel).
type Migrator struct {
	DB         *db.Manager
	Migrations []Migration
	Out        io.Writer // progress output; nil means silent
}

// Status is one row of migrate:status.
type Status struct {
	Connection string
	Name       string
	Batch      int // 0 = pending
}

// Migrate runs every pending migration. conn limits it to one connection ("" = all).
func (m *Migrator) Migrate(ctx context.Context, conn string) error {
	for _, name := range m.connections(conn) {
		ctx := db.Use(ctx, name)
		ran, last, err := m.ran(ctx)
		if err != nil {
			return err
		}
		batch := last + 1
		count := 0
		for _, mg := range m.forConn(name) {
			if _, done := ran[mg.Name]; done {
				continue
			}
			m.printf("  migrating  %s\n", mg.Name)
			if err := m.apply(ctx, mg, true, batch); err != nil {
				return fmt.Errorf("migrate %s: %w", mg.Name, err)
			}
			count++
		}
		if count == 0 {
			m.printf("  [%s] nothing to migrate\n", name)
		}
	}
	return nil
}

// Rollback reverts the last `steps` batches (steps < 1 means 1).
func (m *Migrator) Rollback(ctx context.Context, conn string, steps int) error {
	if steps < 1 {
		steps = 1
	}
	return m.revert(ctx, conn, func(batch, last int) bool { return batch > last-steps })
}

// Reset reverts every migration.
func (m *Migrator) Reset(ctx context.Context, conn string) error {
	return m.revert(ctx, conn, func(int, int) bool { return true })
}

// Fresh drops every table and runs all migrations again.
func (m *Migrator) Fresh(ctx context.Context, conn string) error {
	for _, name := range m.connections(conn) {
		m.printf("  [%s] dropping all tables\n", name)
		if err := schema.DropAllTables(db.Use(ctx, name)); err != nil {
			return err
		}
	}
	return m.Migrate(ctx, conn)
}

// Status lists every known migration and whether it ran.
func (m *Migrator) Status(ctx context.Context, conn string) ([]Status, error) {
	var out []Status
	for _, name := range m.connections(conn) {
		ran, _, err := m.ran(db.Use(ctx, name))
		if err != nil {
			return nil, err
		}
		for _, mg := range m.forConn(name) {
			out = append(out, Status{Connection: name, Name: mg.Name, Batch: ran[mg.Name]})
		}
	}
	return out, nil
}

func (m *Migrator) revert(ctx context.Context, conn string, pick func(batch, last int) bool) error {
	for _, name := range m.connections(conn) {
		ctx := db.Use(ctx, name)
		ran, last, err := m.ran(ctx)
		if err != nil {
			return err
		}
		known := map[string]Migration{}
		for _, mg := range m.forConn(name) {
			known[mg.Name] = mg
		}
		var names []string
		for n, b := range ran {
			if pick(b, last) {
				names = append(names, n)
			}
		}
		sort.Sort(sort.Reverse(sort.StringSlice(names)))
		if len(names) == 0 {
			m.printf("  [%s] nothing to roll back\n", name)
		}
		for _, n := range names {
			mg, ok := known[n]
			if !ok {
				return fmt.Errorf("rollback: migration %q ran but is not in the migrations list", n)
			}
			m.printf("  rolling back  %s\n", n)
			if err := m.apply(ctx, mg, false, 0); err != nil {
				return fmt.Errorf("rollback %s: %w", n, err)
			}
		}
	}
	return nil
}

// apply runs Up (and records it) or Down (and forgets it). On SQLite and
// Postgres this is one transaction. MySQL commits DDL implicitly, so there it is not.
func (m *Migrator) apply(ctx context.Context, mg Migration, up bool, batch int) error {
	run := func(ctx context.Context) error {
		q, d, err := db.Q(ctx)
		if err != nil {
			return err
		}
		table := d.Quote("migrations")
		if up {
			if mg.Up == nil {
				return fmt.Errorf("no Up function")
			}
			if err := mg.Up(ctx); err != nil {
				return err
			}
			_, err = q.ExecContext(ctx, "insert into "+table+" (migration, batch) values (?, ?)", mg.Name, batch)
			return err
		}
		if mg.Down == nil {
			return fmt.Errorf("no Down function")
		}
		if err := mg.Down(ctx); err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, "delete from "+table+" where migration = ?", mg.Name)
		return err
	}
	conn, err := db.Current(ctx)
	if err != nil {
		return err
	}
	if conn.Dialect != db.MySQL {
		return db.Transaction(ctx, run)
	}
	return run(ctx)
}

// ran returns migration name -> batch, and the highest batch.
func (m *Migrator) ran(ctx context.Context) (map[string]int, int, error) {
	exists, err := schema.HasTable(ctx, "migrations")
	if err != nil {
		return nil, 0, err
	}
	if !exists {
		err := schema.Create(ctx, "migrations", func(t *schema.Blueprint) {
			t.ID()
			t.String("migration").Unique()
			t.Integer("batch")
		})
		if err != nil {
			return nil, 0, err
		}
	}
	q, d, err := db.Q(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.QueryContext(ctx, "select migration, batch from "+d.Quote("migrations"))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out, last := map[string]int{}, 0
	for rows.Next() {
		var name string
		var batch int
		if err := rows.Scan(&name, &batch); err != nil {
			return nil, 0, err
		}
		out[name] = batch
		last = max(last, batch)
	}
	return out, last, rows.Err()
}

// connections returns the connection names to work on.
func (m *Migrator) connections(only string) []string {
	if only != "" {
		return []string{only}
	}
	seen := map[string]bool{}
	var out []string
	for _, mg := range m.Migrations {
		n := m.connName(mg)
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		out = []string{m.DB.Default()}
	}
	sort.Strings(out)
	return out
}

func (m *Migrator) connName(mg Migration) string {
	if mg.Connection == "" {
		return m.DB.Default()
	}
	return mg.Connection
}

func (m *Migrator) forConn(name string) []Migration {
	var out []Migration
	for _, mg := range m.Migrations {
		if m.connName(mg) == name {
			out = append(out, mg)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (m *Migrator) printf(format string, args ...any) {
	if m.Out != nil {
		fmt.Fprintf(m.Out, format, args...)
	}
}
