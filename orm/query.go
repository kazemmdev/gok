// Package orm is a small generic data layer: typed queries and writes over
// plain structs, on whichever connection the context selects.
//
//	post, err := orm.FindBy[Post](ctx, "uuid", id)
//	page, err := orm.Query[Post](ctx).Where("status", "published").Latest().Paginate(1, 15)
//	err := orm.Create(ctx, &post)
package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/kazemmdev/gok/db"
)

// ErrNotFound is returned by First, Find and FindBy when no row matches.
// The HTTP layer turns it into a 404.
var ErrNotFound = errors.New("record not found")

// Transaction runs fn in a transaction; see db.Transaction.
var Transaction = db.Transaction

// On selects a named connection for the queries run with the returned ctx.
func On(ctx context.Context, conn string) context.Context { return db.Use(ctx, conn) }

var operators = map[string]bool{"=": true, "!=": true, "<>": true, "<": true, ">": true, "<=": true, ">=": true, "like": true, "not like": true}

type where struct {
	or   bool
	kind string // basic, in, null, notnull, raw, search
	col  string
	op   string
	cols []string
	args []any
}

type order struct{ col, dir string }

// Builder builds a query for model T. Methods chain; errors surface on execution.
type Builder[T any] struct {
	ctx    context.Context
	m      *meta
	wheres []where
	orders []order
	limit  int
	offset int
	err    error
}

// Query starts a query for model T.
func Query[T any](ctx context.Context) *Builder[T] {
	m := metaOf[T]()
	if m.conn != "" {
		ctx = db.Use(ctx, m.conn)
	}
	return &Builder[T]{ctx: ctx, m: m}
}

// Where adds "col = value" or, with an operator, "col op value":
//
//	Where("status", "published")
//	Where("views", ">", 100)
func (b *Builder[T]) Where(col string, args ...any) *Builder[T] { return b.addWhere(false, col, args) }

// OrWhere is Where joined with OR.
func (b *Builder[T]) OrWhere(col string, args ...any) *Builder[T] { return b.addWhere(true, col, args) }

func (b *Builder[T]) addWhere(or bool, col string, args []any) *Builder[T] {
	w := where{or: or, kind: "basic", col: col, op: "="}
	switch len(args) {
	case 1:
		w.args = args
	case 2:
		op, _ := args[0].(string)
		op = strings.ToLower(op)
		if !operators[op] {
			b.err = fmt.Errorf("orm: unsupported operator %v", args[0])
			return b
		}
		w.op, w.args = op, args[1:]
	default:
		b.err = fmt.Errorf("orm: Where(%q) needs a value or an operator and a value", col)
		return b
	}
	b.wheres = append(b.wheres, w)
	return b
}

// WhereIn adds "col in (...)". values must be a slice; an empty slice matches nothing.
func (b *Builder[T]) WhereIn(col string, values any) *Builder[T] {
	v := reflect.ValueOf(values)
	if v.Kind() != reflect.Slice {
		b.err = fmt.Errorf("orm: WhereIn(%q) needs a slice", col)
		return b
	}
	args := make([]any, v.Len())
	for i := range args {
		args[i] = v.Index(i).Interface()
	}
	b.wheres = append(b.wheres, where{kind: "in", col: col, args: args})
	return b
}

// WhereNull adds "col is null".
func (b *Builder[T]) WhereNull(col string) *Builder[T] {
	b.wheres = append(b.wheres, where{kind: "null", col: col})
	return b
}

// WhereNotNull adds "col is not null".
func (b *Builder[T]) WhereNotNull(col string) *Builder[T] {
	b.wheres = append(b.wheres, where{kind: "notnull", col: col})
	return b
}

// WhereRaw adds a raw condition with ? placeholders.
func (b *Builder[T]) WhereRaw(sql string, args ...any) *Builder[T] {
	b.wheres = append(b.wheres, where{kind: "raw", op: sql, args: args})
	return b
}

// Search matches term (LIKE %term%) against any of the columns. An empty term is ignored.
func (b *Builder[T]) Search(term string, cols ...string) *Builder[T] {
	if strings.TrimSpace(term) == "" || len(cols) == 0 {
		return b
	}
	b.wheres = append(b.wheres, where{kind: "search", cols: cols, args: []any{"%" + term + "%"}})
	return b
}

// OrderBy sorts by a column; dir is "asc" (default) or "desc".
func (b *Builder[T]) OrderBy(col string, dir ...string) *Builder[T] {
	d := "asc"
	if len(dir) > 0 {
		d = strings.ToLower(dir[0])
	}
	if d != "asc" && d != "desc" {
		b.err = fmt.Errorf("orm: order direction must be asc or desc, got %q", d)
		return b
	}
	b.orders = append(b.orders, order{col, d})
	return b
}

// Latest sorts newest first (created_at, then id).
func (b *Builder[T]) Latest() *Builder[T] { return b.byAge("desc") }

// Oldest sorts oldest first.
func (b *Builder[T]) Oldest() *Builder[T] { return b.byAge("asc") }

func (b *Builder[T]) byAge(dir string) *Builder[T] {
	if _, ok := b.m.byCol["created_at"]; ok {
		b.OrderBy("created_at", dir)
	}
	if _, ok := b.m.byCol["id"]; ok {
		b.OrderBy("id", dir)
	}
	return b
}

// Limit caps the number of rows.
func (b *Builder[T]) Limit(n int) *Builder[T] { b.limit = n; return b }

// Offset skips rows.
func (b *Builder[T]) Offset(n int) *Builder[T] { b.offset = n; return b }

// Get returns every matching row.
func (b *Builder[T]) Get() ([]T, error) {
	q, d, err := b.prepare()
	if err != nil {
		return nil, err
	}
	sqlStr, args := b.compileSelect(d, b.columns(d))
	rows, err := q.QueryContext(b.ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAll[T](rows, b.m)
}

// First returns the first matching row or ErrNotFound.
func (b *Builder[T]) First() (*T, error) {
	saved := b.limit
	b.limit = 1
	items, err := b.Get()
	b.limit = saved
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrNotFound
	}
	return &items[0], nil
}

// Count returns the number of matching rows (ignores order, limit, offset).
func (b *Builder[T]) Count() (int64, error) {
	q, d, err := b.prepare()
	if err != nil {
		return 0, err
	}
	whereSQL, args := b.compileWhere(d)
	var n int64
	err = q.QueryRowContext(b.ctx, "select count(*) from "+d.Quote(b.m.table)+whereSQL, args...).Scan(&n)
	return n, err
}

// Exists reports whether any row matches.
func (b *Builder[T]) Exists() (bool, error) {
	n, err := b.Count()
	return n > 0, err
}

// Page is one page of results; it is what list endpoints return.
type Page[T any] struct {
	Data []T      `json:"data"`
	Meta PageMeta `json:"meta"`
}

// PageMeta describes where a page sits in the full result.
type PageMeta struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	LastPage    int   `json:"last_page"`
}

// Paginate returns one page. page starts at 1; perPage is clamped to 1..100 (default 15).
func (b *Builder[T]) Paginate(page, perPage int) (*Page[T], error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}
	perPage = min(perPage, 100)
	total, err := b.Count()
	if err != nil {
		return nil, err
	}
	sl, so := b.limit, b.offset
	b.limit, b.offset = perPage, (page-1)*perPage
	items, err := b.Get()
	b.limit, b.offset = sl, so
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []T{}
	}
	last := int((total + int64(perPage) - 1) / int64(perPage))
	return &Page[T]{Data: items, Meta: PageMeta{CurrentPage: page, PerPage: perPage, Total: total, LastPage: max(last, 1)}}, nil
}

// MapPage converts a page of models into a page of something else (usually resources).
func MapPage[T, R any](p *Page[T], fn func(*T) R) *Page[R] {
	out := &Page[R]{Data: make([]R, len(p.Data)), Meta: p.Meta}
	for i := range p.Data {
		out.Data[i] = fn(&p.Data[i])
	}
	return out
}

// Update sets columns on every matching row and returns how many changed.
func (b *Builder[T]) Update(values map[string]any) (int64, error) {
	q, d, err := b.prepare()
	if err != nil {
		return 0, err
	}
	if len(values) == 0 {
		return 0, nil
	}
	cols := sortedKeys(values)
	sets := make([]string, len(cols))
	args := make([]any, 0, len(cols))
	for i, c := range cols {
		sets[i] = d.Quote(c) + " = ?"
		args = append(args, values[c])
	}
	whereSQL, wargs := b.compileWhere(d)
	res, err := q.ExecContext(b.ctx, "update "+d.Quote(b.m.table)+" set "+strings.Join(sets, ", ")+whereSQL, append(args, wargs...)...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Delete removes every matching row and returns how many were deleted.
func (b *Builder[T]) Delete() (int64, error) {
	q, d, err := b.prepare()
	if err != nil {
		return 0, err
	}
	whereSQL, args := b.compileWhere(d)
	res, err := q.ExecContext(b.ctx, "delete from "+d.Quote(b.m.table)+whereSQL, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (b *Builder[T]) prepare() (db.Querier, db.Dialect, error) {
	if b.err != nil {
		return nil, 0, b.err
	}
	return db.Q(b.ctx)
}

func (b *Builder[T]) columns(d db.Dialect) string {
	cols := make([]string, len(b.m.fields))
	for i, f := range b.m.fields {
		cols[i] = d.Quote(f.col)
	}
	return strings.Join(cols, ", ")
}

func (b *Builder[T]) compileSelect(d db.Dialect, cols string) (string, []any) {
	whereSQL, args := b.compileWhere(d)
	var sb strings.Builder
	sb.WriteString("select " + cols + " from " + d.Quote(b.m.table) + whereSQL)
	if len(b.orders) > 0 {
		parts := make([]string, len(b.orders))
		for i, o := range b.orders {
			parts[i] = d.Quote(o.col) + " " + o.dir
		}
		sb.WriteString(" order by " + strings.Join(parts, ", "))
	}
	if b.limit > 0 {
		sb.WriteString(fmt.Sprintf(" limit %d", b.limit))
	}
	if b.offset > 0 {
		if b.limit == 0 { // MySQL and SQLite need a limit before an offset
			switch d {
			case db.MySQL:
				sb.WriteString(" limit 18446744073709551615")
			case db.SQLite:
				sb.WriteString(" limit -1")
			}
		}
		sb.WriteString(fmt.Sprintf(" offset %d", b.offset))
	}
	return sb.String(), args
}

func (b *Builder[T]) compileWhere(d db.Dialect) (string, []any) {
	if len(b.wheres) == 0 {
		return "", nil
	}
	var sb strings.Builder
	var args []any
	for i, w := range b.wheres {
		if i > 0 {
			if w.or {
				sb.WriteString(" or ")
			} else {
				sb.WriteString(" and ")
			}
		}
		switch w.kind {
		case "basic":
			sb.WriteString(d.Quote(w.col) + " " + w.op + " ?")
		case "in":
			if len(w.args) == 0 {
				sb.WriteString("1 = 0")
			} else {
				sb.WriteString(d.Quote(w.col) + " in (" + strings.TrimSuffix(strings.Repeat("?, ", len(w.args)), ", ") + ")")
			}
		case "null":
			sb.WriteString(d.Quote(w.col) + " is null")
		case "notnull":
			sb.WriteString(d.Quote(w.col) + " is not null")
		case "raw":
			sb.WriteString("(" + w.op + ")")
		case "search":
			parts := make([]string, len(w.cols))
			for j, c := range w.cols {
				if d == db.Postgres { // like is case-sensitive there
					parts[j] = d.Quote(c) + "::text ilike ?"
				} else {
					parts[j] = d.Quote(c) + " like ?"
				}
				if j > 0 {
					args = append(args, w.args[0])
				}
			}
			sb.WriteString("(" + strings.Join(parts, " or ") + ")")
		}
		args = append(args, w.args...)
	}
	return " where " + sb.String(), args
}

func scanAll[T any](rows *sql.Rows, m *meta) ([]T, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var out []T
	for rows.Next() {
		var item T
		v := reflect.ValueOf(&item).Elem()
		dests := make([]any, len(cols))
		ptrs := make([]reflect.Value, len(cols))
		for i, c := range cols {
			f, ok := m.byCol[c]
			if !ok {
				dests[i] = new(any)
				continue
			}
			// Scan into **T so NULL leaves the field at its zero value.
			p := reflect.New(reflect.PointerTo(f.typ))
			ptrs[i] = p
			dests[i] = p.Interface()
		}
		if err := rows.Scan(dests...); err != nil {
			return nil, err
		}
		for i, c := range cols {
			if !ptrs[i].IsValid() || ptrs[i].Elem().IsNil() {
				continue
			}
			v.FieldByIndex(m.byCol[c].index).Set(ptrs[i].Elem().Elem())
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
