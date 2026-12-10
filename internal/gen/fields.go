// Package gen is the code-generation core behind the gok CLI: field parsing,
// naming, stub rendering and registering new items in the project's lists.
package gen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kazemmdev/gok/orm"
	"github.com/kazemmdev/gok/schema"
)

// Field is one column given on the command line as name:type[:modifier...].
//
//	title:string            body:text:nullable        price:decimal=12,2
//	status:string:default=draft:index                 author_id:foreign=users
type Field struct {
	Name     string // snake_case column and JSON name
	GoName   string // Go field name
	Type     string
	Arg      string // after "=" in the type: length, precision or referenced table
	Nullable bool
	Unique   bool
	Index    bool
	Default  string
	HasDef   bool
}

// Types lists the supported field types.
var Types = []string{"string", "text", "int", "bigint", "bool", "decimal", "float", "timestamp", "date", "json", "uuid", "foreign"}

// ParseFields parses every name:type spec.
func ParseFields(specs []string) ([]Field, error) {
	var out []Field
	seen := map[string]bool{}
	for _, s := range specs {
		f, err := ParseField(s)
		if err != nil {
			return nil, err
		}
		if seen[f.Name] {
			return nil, fmt.Errorf("field %q is given twice", f.Name)
		}
		switch f.Name {
		case "id", "uuid", "created_at", "updated_at":
			return nil, fmt.Errorf("field %q is added automatically; leave it out", f.Name)
		}
		seen[f.Name] = true
		out = append(out, f)
	}
	return out, nil
}

// ParseField parses one spec.
func ParseField(spec string) (Field, error) {
	parts := strings.Split(spec, ":")
	name := orm.Snake(strings.TrimSpace(parts[0]))
	if name == "" || !isIdent(name) {
		return Field{}, fmt.Errorf("bad field name in %q", spec)
	}
	f := Field{Name: name, GoName: GoName(name), Type: "string"}
	if len(parts) > 1 && parts[1] != "" {
		f.Type, f.Arg, _ = strings.Cut(parts[1], "=")
	}
	if !contains(Types, f.Type) {
		return Field{}, fmt.Errorf("field %q: unknown type %q (use one of: %s)", name, f.Type, strings.Join(Types, ", "))
	}
	if f.Type == "foreign" && !strings.HasSuffix(name, "_id") {
		return Field{}, fmt.Errorf("field %q: foreign keys must end in _id", name)
	}
	for _, mod := range parts[min(2, len(parts)):] {
		key, val, _ := strings.Cut(mod, "=")
		switch key {
		case "nullable":
			f.Nullable = true
		case "unique":
			f.Unique = true
		case "index":
			f.Index = true
		case "default":
			switch f.Type {
			case "text", "json", "timestamp", "date", "foreign":
				return Field{}, fmt.Errorf("field %q: %s columns cannot have a default", name, f.Type)
			}
			f.Default, f.HasDef = val, true
		default:
			return Field{}, fmt.Errorf("field %q: unknown modifier %q (nullable, unique, index, default=x)", name, key)
		}
	}
	return f, nil
}

// baseType is the Go type before nullability.
func (f Field) baseType() string {
	switch f.Type {
	case "int":
		return "int"
	case "bigint", "foreign":
		return "int64"
	case "bool":
		return "bool"
	case "decimal", "float":
		return "float64"
	case "timestamp", "date":
		return "time.Time"
	case "json":
		return "json.RawMessage"
	}
	return "string"
}

// GoType is the field's Go type; nullable fields are pointers.
func (f Field) GoType() string {
	if f.Type == "json" || !f.Nullable {
		return f.baseType()
	}
	return "*" + f.baseType()
}

// InputType is the type in the request DTO. A field with a default is a
// pointer there, so "not sent" can be told apart from a zero value.
func (f Field) InputType() string {
	if f.HasDef && !f.Nullable {
		return "*" + f.baseType()
	}
	return f.GoType()
}

// FillStmt copies the field from the input DTO `in` onto the model `m`.
func (f Field) FillStmt() string {
	switch {
	case !f.HasDef:
		return fmt.Sprintf("m.%s = in.%s", f.GoName, f.GoName)
	case f.Nullable:
		return fmt.Sprintf("if in.%s != nil {\n\t\tm.%s = in.%s\n\t}", f.GoName, f.GoName, f.GoName)
	default:
		return fmt.Sprintf("if in.%s != nil {\n\t\tm.%s = *in.%s\n\t}", f.GoName, f.GoName, f.GoName)
	}
}

// GoDefault is the default as a Go expression for a new model, or "".
func (f Field) GoDefault() string {
	if !f.HasDef || f.Default == "null" {
		return ""
	}
	lit := f.defaultLiteral()
	if f.Nullable {
		return "orm.Ptr(" + f.baseType() + "(" + lit + "))"
	}
	return lit
}

// SchemaCall is the Blueprint call for a migration.
func (f Field) SchemaCall() string {
	var b strings.Builder
	q := strconv.Quote(f.Name)
	switch f.Type {
	case "string":
		if f.Arg != "" {
			fmt.Fprintf(&b, "t.String(%s, %s)", q, f.Arg)
		} else {
			fmt.Fprintf(&b, "t.String(%s)", q)
		}
	case "text":
		fmt.Fprintf(&b, "t.Text(%s)", q)
	case "int":
		fmt.Fprintf(&b, "t.Integer(%s)", q)
	case "bigint":
		fmt.Fprintf(&b, "t.BigInteger(%s)", q)
	case "bool":
		fmt.Fprintf(&b, "t.Boolean(%s)", q)
	case "decimal":
		if f.Arg != "" {
			fmt.Fprintf(&b, "t.Decimal(%s, %s)", q, f.Arg)
		} else {
			fmt.Fprintf(&b, "t.Decimal(%s)", q)
		}
	case "float":
		fmt.Fprintf(&b, "t.Float(%s)", q)
	case "timestamp":
		fmt.Fprintf(&b, "t.Timestamp(%s)", q)
	case "date":
		fmt.Fprintf(&b, "t.Date(%s)", q)
	case "json":
		fmt.Fprintf(&b, "t.JSON(%s)", q)
	case "uuid":
		fmt.Fprintf(&b, "t.UUID(%s)", q)
	case "foreign":
		fmt.Fprintf(&b, "t.ForeignID(%s)", q)
	}
	if f.Nullable || f.Type == "json" && !f.HasDef {
		b.WriteString(".Nullable()")
	}
	if f.HasDef {
		b.WriteString(".Default(" + f.defaultLiteral() + ")")
	}
	if f.Unique {
		b.WriteString(".Unique()")
	}
	if f.Index {
		b.WriteString(".Index()")
	}
	if f.Type == "foreign" {
		if f.Arg != "" {
			fmt.Fprintf(&b, ".Constrained(%q)", f.Arg)
		} else {
			b.WriteString(".Constrained()")
		}
		if f.Nullable {
			b.WriteString(".NullOnDelete()")
		} else {
			b.WriteString(".CascadeOnDelete()")
		}
	}
	return b.String()
}

func (f Field) defaultLiteral() string {
	switch f.Type {
	case "bool", "int", "bigint", "decimal", "float":
		if f.Default == "" {
			return "nil"
		}
		return f.Default
	}
	if f.Default == "null" {
		return "nil"
	}
	return strconv.Quote(f.Default)
}

// ValidateTag is the struct tag part for the input DTO, with a leading space.
func (f Field) ValidateTag() string {
	var rules []string
	required := !f.Nullable && !f.HasDef
	switch f.Type {
	case "string", "text", "uuid", "timestamp", "date":
		if required {
			rules = append(rules, "required")
		} else {
			rules = append(rules, "omitempty")
		}
	case "foreign":
		if required {
			rules = append(rules, "required", "gt=0")
		}
	}
	switch f.Type {
	case "string":
		n := "255"
		if f.Arg != "" {
			n = f.Arg
		}
		rules = append(rules, "max="+n)
	case "uuid":
		rules = append(rules, "uuid")
	}
	if len(rules) == 0 || len(rules) == 1 && rules[0] == "omitempty" {
		return ""
	}
	return ` validate:"` + strings.Join(rules, ",") + `"`
}

// Required reports whether a create request must send the field.
func (f Field) Required() bool { return strings.Contains(f.ValidateTag(), "required") }

// Sample is a Go literal used in generated tests; "" means leave it out.
func (f Field) Sample() string {
	switch f.Type {
	case "string":
		sample := "Sample " + strings.ReplaceAll(f.Name, "_", " ")
		if n, err := strconv.Atoi(f.Arg); err == nil && n > 0 && len(sample) > n {
			sample = sample[:n]
		}
		return strconv.Quote(sample)
	case "text":
		return strconv.Quote("Some text.")
	case "int", "bigint":
		return "3"
	case "bool":
		return "true"
	case "decimal", "float":
		return "9.5"
	case "timestamp":
		return `"2026-01-02T15:04:05Z"`
	case "date":
		return `"2026-01-02T00:00:00Z"`
	case "json":
		return `map[string]any{"key": "value"}`
	case "uuid":
		return `"5f0c3c8e-8d2a-4c1e-9a55-7f1f0c7c9b11"`
	}
	return "" // foreign keys need a real parent row
}

// Searchable reports whether the list endpoint's ?search= should look in it.
func (f Field) Searchable() bool { return f.Type == "string" || f.Type == "text" }

// ReferencedTable is the table a foreign field points to.
func (f Field) ReferencedTable() string {
	if f.Arg != "" {
		return f.Arg
	}
	return schema.Plural(strings.TrimSuffix(f.Name, "_id"))
}

func isIdent(s string) bool {
	for i, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' && i > 0) {
			return false
		}
	}
	return true
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
