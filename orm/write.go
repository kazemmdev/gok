package orm

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazemmdev/gok/db"
)

// Ptr returns a pointer to v; handy for nullable fields: Body: orm.Ptr("text").
func Ptr[T any](v T) *T { return &v }

// Find loads a row by its primary key "id".
func Find[T any](ctx context.Context, id any) (*T, error) {
	return Query[T](ctx).Where("id", id).First()
}

// FindBy loads the first row where col = value.
func FindBy[T any](ctx context.Context, col string, value any) (*T, error) {
	return Query[T](ctx).Where(col, value).First()
}

// All loads every row of T.
func All[T any](ctx context.Context) ([]T, error) { return Query[T](ctx).Get() }

// Create inserts m. A zero id is left to the database and set afterwards;
// an empty uuid gets a new one; zero created_at/updated_at are set to now.
func Create[T any](ctx context.Context, m *T) error {
	meta := metaOf[T]()
	ctx = withConn(ctx, meta)
	q, d, err := db.Q(ctx)
	if err != nil {
		return err
	}
	v := reflect.ValueOf(m).Elem()
	now := time.Now().UTC().Truncate(time.Second)
	fill(v, meta, "uuid", func(f reflect.Value) {
		if f.Kind() == reflect.String && f.String() == "" {
			f.SetString(uuid.NewString())
		}
	})
	for _, col := range []string{"created_at", "updated_at"} {
		fill(v, meta, col, func(f reflect.Value) { setNowIfZero(f, now) })
	}
	var cols, marks []string
	var args []any
	var pk reflect.Value
	for _, f := range meta.fields {
		fv := v.FieldByIndex(f.index)
		if f.col == "id" {
			pk = fv
			if fv.IsZero() {
				continue
			}
		}
		cols = append(cols, d.Quote(f.col))
		marks = append(marks, "?")
		args = append(args, fv.Interface())
	}
	insert := fmt.Sprintf("insert into %s (%s) values (%s)", d.Quote(meta.table), strings.Join(cols, ", "), strings.Join(marks, ", "))
	wantID := pk.IsValid() && pk.IsZero() && pk.CanInt()
	if d == db.Postgres && wantID { // no LastInsertId there: ask for the id back
		var id int64
		if err := q.QueryRowContext(ctx, insert+" returning "+d.Quote("id"), args...).Scan(&id); err != nil {
			return err
		}
		pk.SetInt(id)
		return nil
	}
	res, err := q.ExecContext(ctx, insert, args...)
	if err != nil {
		return err
	}
	if wantID {
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		pk.SetInt(id)
	}
	return nil
}

// Save writes every column of m back to its row (matched by id) and sets updated_at.
func Save[T any](ctx context.Context, m *T) error {
	meta := metaOf[T]()
	id, err := pkValue(m, meta)
	if err != nil {
		return err
	}
	v := reflect.ValueOf(m).Elem()
	fill(v, meta, "updated_at", func(f reflect.Value) { setNow(f, time.Now().UTC().Truncate(time.Second)) })
	values := map[string]any{}
	for _, f := range meta.fields {
		if f.col != "id" {
			values[f.col] = v.FieldByIndex(f.index).Interface()
		}
	}
	_, err = Query[T](ctx).Where("id", id).Update(values)
	return err
}

// Delete removes m's row (matched by id).
func Delete[T any](ctx context.Context, m *T) error {
	meta := metaOf[T]()
	id, err := pkValue(m, meta)
	if err != nil {
		return err
	}
	_, err = Query[T](ctx).Where("id", id).Delete()
	return err
}

func pkValue[T any](m *T, meta *meta) (any, error) {
	f, ok := meta.byCol["id"]
	if !ok {
		return nil, fmt.Errorf("orm: %s has no id column", meta.table)
	}
	return reflect.ValueOf(m).Elem().FieldByIndex(f.index).Interface(), nil
}

func withConn(ctx context.Context, m *meta) context.Context {
	if m.conn != "" {
		return db.Use(ctx, m.conn)
	}
	return ctx
}

func fill(v reflect.Value, m *meta, col string, fn func(reflect.Value)) {
	if f, ok := m.byCol[col]; ok {
		fn(v.FieldByIndex(f.index))
	}
}

var timeType = reflect.TypeOf(time.Time{})

func setNowIfZero(f reflect.Value, now time.Time) {
	switch {
	case f.Type() == timeType && f.Interface().(time.Time).IsZero():
		f.Set(reflect.ValueOf(now))
	case f.Kind() == reflect.Pointer && f.Type().Elem() == timeType && f.IsNil():
		f.Set(reflect.ValueOf(&now))
	}
}

func setNow(f reflect.Value, now time.Time) {
	switch {
	case f.Type() == timeType:
		f.Set(reflect.ValueOf(now))
	case f.Kind() == reflect.Pointer && f.Type().Elem() == timeType:
		f.Set(reflect.ValueOf(&now))
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
