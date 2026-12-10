package orm

import (
	"reflect"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/kazemmdev/gok/schema"
)

// Model is embedded in your structs to get the usual columns.
// The uuid is the public id used in URLs; id stays internal.
//
//	type Post struct {
//		orm.Model
//		Title string `db:"title"`
//	}
type Model struct {
	ID        int64     `db:"id"`
	UUID      string    `db:"uuid"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Tabler lets a model choose its table name. The default is the snake_case
// plural of the type name (BlogPost -> blog_posts).
type Tabler interface{ TableName() string }

// Connector lets a model live on a named connection other than the default.
type Connector interface{ Connection() string }

type field struct {
	col   string
	index []int
	typ   reflect.Type
}

type meta struct {
	table  string
	conn   string
	fields []*field
	byCol  map[string]*field
}

var metas sync.Map // reflect.Type -> *meta

func metaOf[T any]() *meta {
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() != reflect.Struct {
		panic("orm: models must be structs, got " + t.String())
	}
	if m, ok := metas.Load(t); ok {
		return m.(*meta)
	}
	m := &meta{byCol: map[string]*field{}}
	collect(t, nil, m)
	m.table = schema.Plural(Snake(t.Name()))
	if tb, ok := any(&zero).(Tabler); ok {
		m.table = tb.TableName()
	}
	if c, ok := any(&zero).(Connector); ok {
		m.conn = c.Connection()
	}
	metas.Store(t, m)
	return m
}

func collect(t reflect.Type, parent []int, m *meta) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		idx := append(append([]int{}, parent...), i)
		tag := f.Tag.Get("db")
		if tag == "-" {
			continue
		}
		if f.Anonymous && f.Type.Kind() == reflect.Struct && tag == "" {
			collect(f.Type, idx, m)
			continue
		}
		if !f.IsExported() {
			continue
		}
		col := strings.Split(tag, ",")[0]
		if col == "" {
			col = Snake(f.Name)
		}
		fd := &field{col: col, index: idx, typ: f.Type}
		m.fields = append(m.fields, fd)
		m.byCol[col] = fd
	}
}

// Snake converts CamelCase to snake_case (UserID -> user_id).
func Snake(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 && (unicode.IsLower(runes[i-1]) || (i+1 < len(runes) && unicode.IsLower(runes[i+1]))) {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
