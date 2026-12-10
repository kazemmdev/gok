// Package schema is a table builder used inside migrations.
// The same Blueprint compiles to SQLite, MySQL, MariaDB or PostgreSQL depending on the connection.
//
//	schema.Create(ctx, "posts", func(t *schema.Blueprint) {
//		t.ID()
//		t.UUID("uuid").Unique()
//		t.String("title")
//		t.Text("body").Nullable()
//		t.ForeignID("user_id").Constrained().CascadeOnDelete()
//		t.Timestamps()
//	})
package schema

// Blueprint collects the columns and commands for one table.
type Blueprint struct {
	table    string
	create   bool
	columns  []*Column
	commands []command
}

// Column is one column definition; its methods are chainable.
type Column struct {
	name      string
	kind      string // id, string, text, longtext, integer, biginteger, boolean, decimal, float, date, datetime, json, uuid, foreignid
	length    int
	precision int
	scale     int
	nullable  bool
	unsigned  bool
	unique    bool
	index     bool
	hasDef    bool
	def       any
	foreign   *foreign
}

// Raw marks a default value that must not be quoted, e.g. Raw("CURRENT_TIMESTAMP").
type Raw string

type foreign struct {
	column   string
	table    string
	onDelete string
}

type command struct {
	kind    string // index, unique, dropIndex, dropColumn, renameColumn
	name    string
	columns []string
	to      string
}

func (b *Blueprint) add(name, kind string) *Column {
	c := &Column{name: name, kind: kind}
	b.columns = append(b.columns, c)
	return c
}

// ID adds an auto-increment big integer primary key named "id".
func (b *Blueprint) ID() *Column { return b.add("id", "id") }

// UUID adds a 36-character uuid column.
func (b *Blueprint) UUID(name string) *Column { return b.add(name, "uuid") }

// String adds a varchar column (default length 255).
func (b *Blueprint) String(name string, length ...int) *Column {
	c := b.add(name, "string")
	c.length = 255
	if len(length) > 0 {
		c.length = length[0]
	}
	return c
}

// Text adds a text column.
func (b *Blueprint) Text(name string) *Column { return b.add(name, "text") }

// LongText adds a long text column.
func (b *Blueprint) LongText(name string) *Column { return b.add(name, "longtext") }

// Integer adds an int column.
func (b *Blueprint) Integer(name string) *Column { return b.add(name, "integer") }

// BigInteger adds a bigint column.
func (b *Blueprint) BigInteger(name string) *Column { return b.add(name, "biginteger") }

// Boolean adds a boolean (tinyint(1)) column.
func (b *Blueprint) Boolean(name string) *Column { return b.add(name, "boolean") }

// Decimal adds a decimal(precision, scale) column; defaults to (10, 2).
func (b *Blueprint) Decimal(name string, precisionScale ...int) *Column {
	c := b.add(name, "decimal")
	c.precision, c.scale = 10, 2
	if len(precisionScale) > 0 {
		c.precision = precisionScale[0]
	}
	if len(precisionScale) > 1 {
		c.scale = precisionScale[1]
	}
	return c
}

// Float adds a double column.
func (b *Blueprint) Float(name string) *Column { return b.add(name, "float") }

// Date adds a date column.
func (b *Blueprint) Date(name string) *Column { return b.add(name, "date") }

// Timestamp adds a datetime column.
func (b *Blueprint) Timestamp(name string) *Column { return b.add(name, "datetime") }

// DateTime is an alias of Timestamp.
func (b *Blueprint) DateTime(name string) *Column { return b.add(name, "datetime") }

// JSON adds a json column (text on SQLite).
func (b *Blueprint) JSON(name string) *Column { return b.add(name, "json") }

// Timestamps adds nullable created_at and updated_at columns.
func (b *Blueprint) Timestamps() {
	b.Timestamp("created_at").Nullable()
	b.Timestamp("updated_at").Nullable()
}

// ForeignID adds an unsigned big integer column meant to reference another table.
// Chain Constrained() to add the foreign key.
func (b *Blueprint) ForeignID(name string) *Column {
	c := b.add(name, "foreignid")
	c.unsigned = true
	return c
}

// Index adds an index over the columns.
func (b *Blueprint) Index(columns ...string) {
	b.commands = append(b.commands, command{kind: "index", columns: columns, name: indexName(b.table, columns, "index")})
}

// Unique adds a unique index over the columns.
func (b *Blueprint) Unique(columns ...string) {
	b.commands = append(b.commands, command{kind: "unique", columns: columns, name: indexName(b.table, columns, "unique")})
}

// DropIndex drops an index by name (e.g. "posts_title_index").
func (b *Blueprint) DropIndex(name string) {
	b.commands = append(b.commands, command{kind: "dropIndex", name: name})
}

// DropColumn drops columns (Alter only).
func (b *Blueprint) DropColumn(names ...string) {
	for _, n := range names {
		b.commands = append(b.commands, command{kind: "dropColumn", name: n})
	}
}

// RenameColumn renames a column (Alter only).
func (b *Blueprint) RenameColumn(from, to string) {
	b.commands = append(b.commands, command{kind: "renameColumn", name: from, to: to})
}

// Nullable allows NULL.
func (c *Column) Nullable() *Column { c.nullable = true; return c }

// Unsigned marks an integer column unsigned (MySQL).
func (c *Column) Unsigned() *Column { c.unsigned = true; return c }

// Unique adds a unique index on this column.
func (c *Column) Unique() *Column { c.unique = true; return c }

// Index adds an index on this column.
func (c *Column) Index() *Column { c.index = true; return c }

// Default sets a default value. Strings are quoted; use Raw for expressions.
func (c *Column) Default(v any) *Column { c.hasDef = true; c.def = v; return c }

// Constrained adds a foreign key. The table defaults to the plural of the
// column name without "_id" (user_id -> users); the column is "id".
func (c *Column) Constrained(table ...string) *Column {
	t := ""
	if len(table) > 0 {
		t = table[0]
	} else {
		t = Plural(trimID(c.name))
	}
	c.foreign = &foreign{column: "id", table: t}
	return c
}

// References sets the referenced column and table: References("id", "users").
func (c *Column) References(column, table string) *Column {
	c.foreign = &foreign{column: column, table: table}
	return c
}

// CascadeOnDelete deletes rows when the referenced row is deleted.
func (c *Column) CascadeOnDelete() *Column { c.onDelete("cascade"); return c }

// NullOnDelete sets the column to NULL when the referenced row is deleted.
func (c *Column) NullOnDelete() *Column { c.onDelete("set null"); return c }

// RestrictOnDelete blocks deleting a referenced row.
func (c *Column) RestrictOnDelete() *Column { c.onDelete("restrict"); return c }

func (c *Column) onDelete(action string) {
	if c.foreign == nil {
		c.Constrained()
	}
	c.foreign.onDelete = action
}

func indexName(table string, columns []string, suffix string) string {
	name := table
	for _, c := range columns {
		name += "_" + c
	}
	return name + "_" + suffix
}

func trimID(s string) string {
	if len(s) > 3 && s[len(s)-3:] == "_id" {
		return s[:len(s)-3]
	}
	return s
}

// Plural is a small English pluralizer used for table names.
func Plural(s string) string {
	switch {
	case s == "":
		return s
	case hasSuffix(s, "y") && len(s) > 1 && !isVowel(s[len(s)-2]):
		return s[:len(s)-1] + "ies"
	case hasSuffix(s, "s"), hasSuffix(s, "x"), hasSuffix(s, "z"), hasSuffix(s, "ch"), hasSuffix(s, "sh"):
		return s + "es"
	}
	return s + "s"
}

func hasSuffix(s, suf string) bool { return len(s) >= len(suf) && s[len(s)-len(suf):] == suf }

func isVowel(b byte) bool { return b == 'a' || b == 'e' || b == 'i' || b == 'o' || b == 'u' }
