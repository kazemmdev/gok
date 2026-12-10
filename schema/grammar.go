package schema

import (
	"fmt"
	"strings"

	"github.com/kazemmdev/gok/db"
)

// CompileCreate returns the statements that create the blueprint's table.
func CompileCreate(b *Blueprint, d db.Dialect) []string {
	q := d.Quote
	defs := make([]string, 0, len(b.columns))
	var fks []string
	for _, c := range b.columns {
		defs = append(defs, columnDef(c, d))
		if c.foreign != nil {
			fks = append(fks, foreignDef(b.table, c, d))
		}
	}
	defs = append(defs, fks...)
	sql := fmt.Sprintf("create table %s (%s)", q(b.table), strings.Join(defs, ", "))
	if d == db.MySQL {
		sql += " default character set utf8mb4 collate 'utf8mb4_unicode_ci' engine = InnoDB"
	}
	return append([]string{sql}, indexStatements(b, d)...)
}

// CompileAlter returns the statements that change an existing table.
func CompileAlter(b *Blueprint, d db.Dialect) []string {
	q := d.Quote
	var out []string
	for _, c := range b.columns {
		def := columnDef(c, d)
		if d == db.SQLite {
			if c.foreign != nil { // SQLite can only add a foreign key inline
				def += fmt.Sprintf(" references %s (%s)%s", q(c.foreign.table), q(c.foreign.column), onDelete(c))
			}
			out = append(out, fmt.Sprintf("alter table %s add column %s", q(b.table), def))
			continue
		}
		out = append(out, fmt.Sprintf("alter table %s add %s", q(b.table), def))
		if c.foreign != nil {
			out = append(out, fmt.Sprintf("alter table %s add %s", q(b.table), foreignDef(b.table, c, d)))
		}
	}
	out = append(out, indexStatements(b, d)...)
	for _, cmd := range b.commands {
		switch cmd.kind {
		case "dropColumn":
			out = append(out, fmt.Sprintf("alter table %s drop column %s", q(b.table), q(cmd.name)))
		case "renameColumn":
			out = append(out, fmt.Sprintf("alter table %s rename column %s to %s", q(b.table), q(cmd.name), q(cmd.to)))
		case "dropIndex":
			if d == db.MySQL {
				out = append(out, fmt.Sprintf("alter table %s drop index %s", q(b.table), q(cmd.name)))
			} else {
				out = append(out, fmt.Sprintf("drop index %s", q(cmd.name)))
			}
		}
	}
	return out
}

func indexStatements(b *Blueprint, d db.Dialect) []string {
	q := d.Quote
	var out []string
	create := func(kind, name string, cols []string) {
		quoted := make([]string, len(cols))
		for i, c := range cols {
			quoted[i] = q(c)
		}
		u := ""
		if kind == "unique" {
			u = "unique "
		}
		out = append(out, fmt.Sprintf("create %sindex %s on %s (%s)", u, q(name), q(b.table), strings.Join(quoted, ", ")))
	}
	for _, c := range b.columns {
		if c.unique {
			create("unique", indexName(b.table, []string{c.name}, "unique"), []string{c.name})
		}
		if c.index {
			create("index", indexName(b.table, []string{c.name}, "index"), []string{c.name})
		}
	}
	for _, cmd := range b.commands {
		if cmd.kind == "index" || cmd.kind == "unique" {
			create(cmd.kind, cmd.name, cmd.columns)
		}
	}
	return out
}

func foreignDef(table string, c *Column, d db.Dialect) string {
	q := d.Quote
	fk := fmt.Sprintf("foreign key (%s) references %s (%s)%s", q(c.name), q(c.foreign.table), q(c.foreign.column), onDelete(c))
	if d == db.SQLite {
		return fk
	}
	return fmt.Sprintf("constraint %s %s", q(table+"_"+c.name+"_foreign"), fk)
}

func onDelete(c *Column) string {
	if c.foreign.onDelete == "" {
		return ""
	}
	return " on delete " + c.foreign.onDelete
}

func columnDef(c *Column, d db.Dialect) string {
	name := d.Quote(c.name)
	if c.kind == "id" {
		switch d {
		case db.MySQL:
			return name + " bigint unsigned not null auto_increment primary key"
		case db.Postgres:
			return name + " bigserial primary key not null"
		}
		return name + " integer primary key autoincrement not null"
	}
	parts := []string{name, columnType(c, d)}
	if d == db.MySQL && c.unsigned && isInteger(c.kind) {
		parts = append(parts, "unsigned")
	}
	if c.nullable {
		parts = append(parts, "null")
	} else {
		parts = append(parts, "not null")
	}
	if c.hasDef {
		parts = append(parts, "default "+defaultValue(c.def, d))
	}
	return strings.Join(parts, " ")
}

func isInteger(kind string) bool {
	return kind == "integer" || kind == "biginteger" || kind == "foreignid"
}

func columnType(c *Column, d db.Dialect) string {
	if d == db.Postgres {
		switch c.kind {
		case "string":
			return fmt.Sprintf("varchar(%d)", c.length)
		case "text", "longtext":
			return "text"
		case "integer":
			return "integer"
		case "biginteger", "foreignid":
			return "bigint"
		case "boolean":
			return "boolean"
		case "decimal":
			return fmt.Sprintf("decimal(%d, %d)", c.precision, c.scale)
		case "float":
			return "double precision"
		case "date":
			return "date"
		case "datetime":
			return "timestamp(0) without time zone"
		case "json":
			return "json"
		case "uuid":
			return "uuid"
		}
	}
	if d == db.MySQL {
		switch c.kind {
		case "string":
			return fmt.Sprintf("varchar(%d)", c.length)
		case "text":
			return "text"
		case "longtext":
			return "longtext"
		case "integer":
			return "int"
		case "biginteger", "foreignid":
			return "bigint"
		case "boolean":
			return "tinyint(1)"
		case "decimal":
			return fmt.Sprintf("decimal(%d, %d)", c.precision, c.scale)
		case "float":
			return "double"
		case "date":
			return "date"
		case "datetime":
			return "datetime"
		case "json":
			return "json"
		case "uuid":
			return "char(36)"
		}
	}
	switch c.kind {
	case "string":
		return fmt.Sprintf("varchar(%d)", c.length)
	case "text", "longtext", "json":
		return "text"
	case "integer", "biginteger", "foreignid":
		return "integer"
	case "boolean":
		return "tinyint(1)"
	case "decimal":
		return fmt.Sprintf("numeric(%d, %d)", c.precision, c.scale)
	case "float":
		return "float"
	case "date":
		return "date"
	case "datetime":
		return "datetime"
	case "uuid":
		return "varchar(36)"
	}
	return c.kind
}

func defaultValue(v any, d db.Dialect) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case Raw:
		return string(x)
	case bool:
		if d == db.Postgres {
			return fmt.Sprint(x)
		}
		if x {
			return "1"
		}
		return "0"
	case string:
		return "'" + strings.ReplaceAll(x, "'", "''") + "'"
	default:
		return fmt.Sprint(x)
	}
}
