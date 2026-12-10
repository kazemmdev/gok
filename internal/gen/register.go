package gen

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
)

// AddToList appends expr to the composite literal assigned to `var <name> = []T{...}`
// in a Go file, adding importPath when given. It does nothing if expr is already listed.
//
// This is how generators register what they create: migrations.All,
// modules.All, seeders.All and commands.All stay explicit Go the compiler checks.
func AddToList(path, name, expr, importPath string) (bool, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return false, err
	}
	lit := findList(file, name)
	if lit == nil {
		return false, fmt.Errorf("%s: no `var %s = []...{}` list found", path, name)
	}
	for _, el := range lit.Elts {
		if string(src[fset.Position(el.Pos()).Offset:fset.Position(el.End()).Offset]) == expr {
			return false, nil
		}
	}
	// Edit from the end of the file backwards so earlier offsets stay valid.
	rbrace := fset.Position(lit.Rbrace).Offset
	out := string(src[:rbrace]) + newlineIfNeeded(src, rbrace) + expr + ",\n" + string(src[rbrace:])
	if importPath != "" && !hasImport(file, importPath) {
		pos, ok := importInsertPos(fset, file)
		if !ok {
			return false, fmt.Errorf("%s: needs a parenthesised import block", path)
		}
		lead := newlineIfNeeded(src, pos)
		if !hasImportPrefix(file, firstElem(importPath)) {
			lead += "\n" // the service's own imports get their own group
		}
		out = out[:pos] + lead + strconv.Quote(importPath) + "\n" + out[pos:]
	}
	formatted, err := format.Source([]byte(out))
	if err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	return true, os.WriteFile(path, formatted, 0o644)
}

func findList(file *ast.File, name string) *ast.CompositeLit {
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, n := range vs.Names {
				if n.Name == name && i < len(vs.Values) {
					if lit, ok := vs.Values[i].(*ast.CompositeLit); ok {
						return lit
					}
				}
			}
		}
	}
	return nil
}

func hasImport(file *ast.File, path string) bool {
	for _, imp := range file.Imports {
		if p, _ := strconv.Unquote(imp.Path.Value); p == path {
			return true
		}
	}
	return false
}

func importInsertPos(fset *token.FileSet, file *ast.File) (int, bool) {
	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT && gd.Rparen.IsValid() {
			return fset.Position(gd.Rparen).Offset, true
		}
	}
	return 0, false
}

func newlineIfNeeded(src []byte, pos int) string {
	if pos > 0 && src[pos-1] == '\n' {
		return ""
	}
	return "\n"
}

func firstElem(path string) string {
	if i := strings.Index(path, "/"); i >= 0 {
		return path[:i]
	}
	return path
}

func hasImportPrefix(file *ast.File, prefix string) bool {
	for _, imp := range file.Imports {
		if p, _ := strconv.Unquote(imp.Path.Value); firstElem(p) == prefix {
			return true
		}
	}
	return false
}
