package gen

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/kazemmdev/gok/stubs"
)

// Render fills a stub. A file at <root>/stubs/<name>.tmpl overrides the built-in one.
// Go output is gofmt-ed.
func Render(root, name string, data any) ([]byte, error) {
	src, err := os.ReadFile(filepath.Join(root, "stubs", name+".tmpl"))
	if errors.Is(err, os.ErrNotExist) {
		src, err = stubs.FS.ReadFile(name + ".tmpl")
	}
	if err != nil {
		return nil, fmt.Errorf("stub %s: %w", name, err)
	}
	tpl, err := template.New(name).Funcs(template.FuncMap{"quote": func(s string) string { return fmt.Sprintf("%q", s) }}).Parse(string(src))
	if err != nil {
		return nil, fmt.Errorf("stub %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("stub %s: %w", name, err)
	}
	if strings.HasSuffix(name, ".go") {
		out, err := format.Source(buf.Bytes())
		if err != nil {
			return nil, fmt.Errorf("stub %s produced invalid Go: %w\n%s", name, err, buf.String())
		}
		return out, nil
	}
	return buf.Bytes(), nil
}

// Writer writes generated files and remembers what it did.
type Writer struct {
	Root    string
	Force   bool
	Created []string
	Updated []string
}

// Write creates path (relative to Root). It refuses to overwrite unless Force.
func (w *Writer) Write(rel string, content []byte) error {
	path := filepath.Join(w.Root, rel)
	if _, err := os.Stat(path); err == nil && !w.Force {
		return fmt.Errorf("%s already exists (use --force to overwrite)", rel)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return err
	}
	w.Created = append(w.Created, rel)
	return nil
}

// Exists reports whether rel exists under Root.
func (w *Writer) Exists(rel string) bool {
	_, err := os.Stat(filepath.Join(w.Root, rel))
	return err == nil
}
