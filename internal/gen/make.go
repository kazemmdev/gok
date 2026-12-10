package gen

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kazemmdev/gok/orm"
	"github.com/kazemmdev/gok/stubs"
)

// Project is a gok service on disk.
type Project struct {
	Root   string // folder with go.mod
	Module string // go module path
}

// FindProject walks up from dir to the folder holding go.mod and bootstrap/app.go.
func FindProject(dir string) (*Project, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for d := dir; ; d = filepath.Dir(d) {
		if mod, err := modulePath(filepath.Join(d, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(d, "bootstrap", "app.go")); err != nil {
				return nil, fmt.Errorf("%s is a Go module but not a gok service (no bootstrap/app.go)", d)
			}
			return &Project{Root: d, Module: mod}, nil
		}
		if filepath.Dir(d) == d {
			return nil, errors.New("not inside a gok service (no go.mod found); run `gok new <name>` first")
		}
	}
}

func modulePath(gomod string) (string, error) {
	f, err := os.Open(gomod)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`), nil
		}
	}
	return "", fmt.Errorf("%s has no module line", gomod)
}

// apiPrefix reads API_PREFIX from the project's .env.example / .env.
func (p *Project) apiPrefix() string {
	prefix := "/api/v1"
	for _, name := range []string{".env.example", ".env"} {
		data, err := os.ReadFile(filepath.Join(p.Root, name))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if v, ok := strings.CutPrefix(strings.TrimSpace(line), "API_PREFIX="); ok && v != "" {
				prefix = strings.Trim(v, `"'`)
			}
		}
	}
	return prefix
}

type file struct {
	rel     string
	content []byte
}

// commit writes all files, or none if any already exists (unless force).
func commit(w *Writer, files []file) error {
	if !w.Force {
		for _, f := range files {
			if w.Exists(f.rel) {
				return fmt.Errorf("%s already exists (use --force to overwrite)", f.rel)
			}
		}
	}
	for _, f := range files {
		if err := w.Write(f.rel, f.content); err != nil {
			return err
		}
	}
	return nil
}

// ModelOptions says what make:model / make:module should produce.
type ModelOptions struct {
	Name       string
	Fields     []Field
	Connection string // named DB connection; "" = default
	Migration  bool
	DTO        bool
	Actions    bool // actions.go + errors.go
	Handler    bool // handler.go + module.go, registered in modules/modules.go
	Test       bool
	Force      bool
}

// All turns on every part (make:module, make:model --all).
func (o *ModelOptions) All() {
	o.Migration, o.DTO, o.Actions, o.Handler, o.Test = true, true, true, true, true
}

type modelData struct {
	Names
	Fields        []Field
	ModulePath    string
	Prefix        string
	Connection    string
	NeedsTime     bool
	NeedsJSON     bool
	SearchColumns string
	FirstRequired string
	TestSkip      string
}

// MakeModel generates a module folder and, if asked, its migration.
func MakeModel(p *Project, o ModelOptions) (*Writer, error) {
	n := NewNames(o.Name)
	if msg := n.Valid(); msg != "" {
		return nil, errors.New(msg)
	}
	// Each layer needs the ones below it.
	if o.Test {
		o.Handler = true
	}
	if o.Handler {
		o.Actions = true
	}
	if o.Actions {
		o.DTO = true
	}
	d := modelData{Names: n, Fields: o.Fields, ModulePath: p.Module, Prefix: p.apiPrefix(), Connection: o.Connection}
	var search []string
	for _, f := range o.Fields {
		switch f.Type {
		case "timestamp", "date":
			d.NeedsTime = true
		case "json":
			d.NeedsJSON = true
		case "foreign":
			if !f.Nullable && d.TestSkip == "" {
				d.TestSkip = fmt.Sprintf("%s must point at an existing %s row: create one at the top of this test, then remove this Skip", f.Name, f.ReferencedTable())
			}
		}
		if f.Searchable() {
			search = append(search, strconv.Quote(f.Name))
		}
		if f.Required() && d.FirstRequired == "" {
			d.FirstRequired = f.Name
		}
	}
	d.SearchColumns = strings.Join(search, ", ")

	dir := filepath.Join("modules", n.Package)
	parts := []struct {
		on   bool
		stub string
		out  string
	}{
		{true, "model.go", "model.go"},
		{o.DTO, "dto.go", "dto.go"},
		{o.Actions, "errors.go", "errors.go"},
		{o.Actions, "actions.go", "actions.go"},
		{o.Handler, "handler.go", "handler.go"},
		{o.Handler, "module.go", "module.go"},
		{o.Test, "test.go", n.Package + "_test.go"},
	}
	var files []file
	for _, part := range parts {
		if !part.on {
			continue
		}
		out, err := Render(p.Root, part.stub, d)
		if err != nil {
			return nil, err
		}
		files = append(files, file{filepath.Join(dir, part.out), out})
	}
	w := &Writer{Root: p.Root, Force: o.Force}
	if o.Migration {
		mf, mvar, err := migrationFile(p, "create_"+n.Table+"_table", o.Fields, o.Connection)
		if err != nil {
			return nil, err
		}
		files = append(files, mf)
		if err := commit(w, files); err != nil {
			return nil, err
		}
		if err := register(p, w, "database/migrations/migrations.go", mvar, ""); err != nil {
			return w, err
		}
	} else if err := commit(w, files); err != nil {
		return nil, err
	}
	if o.Handler {
		if err := register(p, w, "modules/modules.go", n.Package+".Module", p.Module+"/modules/"+n.Package); err != nil {
			return w, err
		}
	}
	return w, nil
}

func register(p *Project, w *Writer, rel, expr, imp string) error {
	changed, err := AddToList(filepath.Join(p.Root, rel), "All", expr, imp)
	if err != nil {
		return fmt.Errorf("register %s: %w (add it to the list by hand)", expr, err)
	}
	if changed {
		w.Updated = append(w.Updated, rel+" (registered "+expr+")")
	}
	return nil
}

var (
	createRe = regexp.MustCompile(`^create_(\w+)_table$`)
	alterRe  = regexp.MustCompile(`^\w+_(?:to|from|in|on)_(\w+)_table$`)
	tsRe     = regexp.MustCompile(`^(\d{4}_\d{2}_\d{2}_\d{6})_`)
)

type migrationData struct {
	Name       string
	Var        string
	Kind       string // create, alter, blank
	Table      string
	Connection string
	Fields     []Field
	ColumnList string
}

// MakeMigration generates one migration. The body is inferred from the name:
// create_posts_table creates a table, add_slug_to_posts_table alters one.
func MakeMigration(p *Project, name string, fields []Field, conn string, force bool) (*Writer, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if !regexp.MustCompile(`^[a-z][a-z0-9_]*$`).MatchString(name) {
		return nil, fmt.Errorf("migration name %q: use snake_case, e.g. create_posts_table", name)
	}
	f, v, err := migrationFile(p, name, fields, conn)
	if err != nil {
		return nil, err
	}
	w := &Writer{Root: p.Root, Force: force}
	if err := commit(w, []file{f}); err != nil {
		return nil, err
	}
	return w, register(p, w, "database/migrations/migrations.go", v, "")
}

func migrationFile(p *Project, name string, fields []Field, conn string) (file, string, error) {
	d := migrationData{Kind: "blank", Connection: conn, Fields: fields}
	if m := createRe.FindStringSubmatch(name); m != nil {
		d.Kind, d.Table = "create", m[1]
	} else if m := alterRe.FindStringSubmatch(name); m != nil {
		d.Kind, d.Table = "alter", m[1]
	} else if len(fields) > 0 {
		return file{}, "", fmt.Errorf("fields need a name like create_<table>_table or add_<x>_to_<table>_table")
	}
	cols := make([]string, len(fields))
	for i, f := range fields {
		cols[i] = strconv.Quote(f.Name)
	}
	d.ColumnList = strings.Join(cols, ", ")

	dir := filepath.Join(p.Root, "database", "migrations")
	stamp, err := nextStamp(dir)
	if err != nil {
		return file{}, "", err
	}
	d.Name = stamp + "_" + name
	d.Var = uniqueVar(dir, Camel(name))
	out, err := Render(p.Root, "migration.go", d)
	if err != nil {
		return file{}, "", err
	}
	return file{filepath.Join("database", "migrations", d.Name+".go"), out}, d.Var, nil
}

// nextStamp returns now as 2006_01_02_150405, later than every existing migration.
func nextStamp(dir string) (string, error) {
	const layout = "2006_01_02_150405"
	now := time.Now().UTC().Truncate(time.Second)
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	var stamps []string
	for _, e := range entries {
		if m := tsRe.FindStringSubmatch(e.Name()); m != nil {
			stamps = append(stamps, m[1])
		}
	}
	sort.Strings(stamps)
	if len(stamps) > 0 {
		if last, err := time.Parse(layout, stamps[len(stamps)-1]); err == nil && !now.After(last) {
			now = last.Add(time.Second)
		}
	}
	return now.Format(layout), nil
}

func uniqueVar(dir, base string) string {
	taken := map[string]bool{}
	entries, _ := os.ReadDir(dir)
	re := regexp.MustCompile(`(?m)^var (\w+) = migrate\.Migration`)
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		for _, m := range re.FindAllStringSubmatch(string(data), -1) {
			taken[m[1]] = true
		}
	}
	v := base
	for i := 2; taken[v]; i++ {
		v = fmt.Sprintf("%s%d", base, i)
	}
	return v
}

// MakeAction adds modules/<pkg>/actions_<verb>.go with a <Verb><Model> function.
func MakeAction(p *Project, model, action string, force bool) (*Writer, error) {
	n := NewNames(model)
	dir := filepath.Join("modules", n.Package)
	if _, err := os.Stat(filepath.Join(p.Root, dir, "actions.go")); err != nil {
		return nil, fmt.Errorf("%s/actions.go not found; run `gok make:module %s` first", dir, n.Name)
	}
	verb := Studly(action)
	data := struct {
		Names
		Action      string
		ActionHuman string
	}{n, verb, strings.ToLower(verb)}
	out, err := Render(p.Root, "action.go", data)
	if err != nil {
		return nil, err
	}
	w := &Writer{Root: p.Root, Force: force}
	return w, commit(w, []file{{filepath.Join(dir, "actions_"+strings.ToLower(orm.Snake(verb))+".go"), out}})
}

// MakeCommand adds commands/<name>.go and registers it in commands.All.
func MakeCommand(p *Project, name, description string, force bool) (*Writer, error) {
	if !regexp.MustCompile(`^[a-z][a-z0-9:_-]*$`).MatchString(name) {
		return nil, fmt.Errorf("command name %q: use lowercase like report:send", name)
	}
	if description == "" {
		description = "Describe what " + name + " does"
	}
	v := Camel(strings.NewReplacer(":", "_", "-", "_").Replace(name)) + "Command"
	out, err := Render(p.Root, "command.go", map[string]string{"Name": name, "Var": v, "Description": description})
	if err != nil {
		return nil, err
	}
	w := &Writer{Root: p.Root, Force: force}
	fileName := strings.NewReplacer(":", "_", "-", "_").Replace(name) + ".go"
	if err := commit(w, []file{{filepath.Join("commands", fileName), out}}); err != nil {
		return nil, err
	}
	return w, register(p, w, "commands/commands.go", v, "")
}

// MakeSeeder adds database/seeders/<name>.go and registers it in seeders.All.
func MakeSeeder(p *Project, name string, force bool) (*Writer, error) {
	s := Studly(name)
	if !strings.HasSuffix(s, "Seeder") {
		s += "Seeder"
	}
	v := lowerFirst(s)
	out, err := Render(p.Root, "seeder.go", map[string]string{"Name": s, "Var": v})
	if err != nil {
		return nil, err
	}
	w := &Writer{Root: p.Root, Force: force}
	if err := commit(w, []file{{filepath.Join("database", "seeders", orm.Snake(s)+".go"), out}}); err != nil {
		return nil, err
	}
	return w, register(p, w, "database/seeders/seeders.go", v, "")
}

// MakeMiddleware adds shared/middleware/<name>.go.
func MakeMiddleware(p *Project, name string, force bool) (*Writer, error) {
	s := Studly(name)
	out, err := Render(p.Root, "middleware.go", map[string]string{"Name": s})
	if err != nil {
		return nil, err
	}
	w := &Writer{Root: p.Root, Force: force}
	return w, commit(w, []file{{filepath.Join("shared", "middleware", orm.Snake(s)+".go"), out}})
}

// PublishStubs copies the built-in stubs into <root>/stubs for editing.
func PublishStubs(p *Project, force bool) (*Writer, error) {
	entries, err := stubsDir()
	if err != nil {
		return nil, err
	}
	w := &Writer{Root: p.Root, Force: force}
	var files []file
	for name, data := range entries {
		files = append(files, file{filepath.Join("stubs", name), data})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	return w, commit(w, files)
}

func stubsDir() (map[string][]byte, error) {
	entries, err := stubs.FS.ReadDir(".")
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, e := range entries {
		data, err := stubs.FS.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		out[e.Name()] = data
	}
	return out, nil
}
