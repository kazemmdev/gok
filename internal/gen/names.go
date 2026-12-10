package gen

import (
	"go/token"
	"strings"
	"unicode"

	"github.com/kazemmdev/gok/orm"
	"github.com/kazemmdev/gok/schema"
)

// Names holds every spelling of a model name the stubs need.
type Names struct {
	Name        string // BlogPost
	Plural      string // BlogPosts
	Var         string // blogPost
	Package     string // blogpost
	Table       string // blog_posts
	Route       string // blog-posts
	Human       string // blog post
	HumanPlural string // blog posts
}

// NewNames derives the spellings from any input: post, Post, blog_post, BlogPost, blog-post.
func NewNames(input string) Names {
	name := Studly(input)
	snake := orm.Snake(name)
	return Names{
		Name:        name,
		Plural:      Studly(schema.Plural(snake)),
		Var:         lowerFirst(name),
		Package:     strings.ReplaceAll(snake, "_", ""),
		Table:       schema.Plural(snake),
		Route:       strings.ReplaceAll(schema.Plural(snake), "_", "-"),
		Human:       strings.ReplaceAll(snake, "_", " "),
		HumanPlural: strings.ReplaceAll(schema.Plural(snake), "_", " "),
	}
}

// Valid reports a problem with the name, or "".
func (n Names) Valid() string {
	if n.Name == "" || !unicode.IsLetter(rune(n.Name[0])) {
		return "a name must start with a letter"
	}
	if token.IsKeyword(n.Package) || n.Package == "gok" || n.Package == "modules" {
		return "\"" + n.Package + "\" cannot be used as a package name"
	}
	return ""
}

// Studly converts any spelling to UpperCamelCase.
func Studly(s string) string {
	var b strings.Builder
	upper := true
	for _, r := range s {
		if r == '_' || r == '-' || r == ' ' || r == '.' {
			upper = true
			continue
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		if upper {
			b.WriteRune(unicode.ToUpper(r))
			upper = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// GoName converts a snake_case column to a Go field name (user_id -> UserID).
func GoName(snake string) string {
	parts := strings.Split(snake, "_")
	for i, p := range parts {
		switch p {
		case "id", "uuid", "url", "api", "ip", "json", "html", "sql", "http":
			parts[i] = strings.ToUpper(p)
		default:
			parts[i] = Studly(p)
		}
	}
	return strings.Join(parts, "")
}

// Camel converts snake_case to lowerCamelCase.
func Camel(snake string) string { return lowerFirst(Studly(snake)) }

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}
