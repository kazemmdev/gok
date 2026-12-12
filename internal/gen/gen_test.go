package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNames(t *testing.T) {
	n := NewNames("blog_post")
	want := Names{Name: "BlogPost", Plural: "BlogPosts", Var: "blogPost", Package: "blogpost", Table: "blog_posts", Route: "blog-posts", Human: "blog post", HumanPlural: "blog posts"}
	if n != want {
		t.Fatalf("got %+v", n)
	}
	if NewNames("Category").Table != "categories" || NewNames("category").Plural != "Categories" {
		t.Fatal("pluralisation")
	}
	if NewNames("type").Valid() == "" {
		t.Fatal("keyword package name should be rejected")
	}
	if GoName("user_id") != "UserID" || GoName("api_url") != "APIURL" {
		t.Fatal("GoName")
	}
}

func TestParseField(t *testing.T) {
	f, err := ParseField("status:string=20:default=draft:index")
	if err != nil {
		t.Fatal(err)
	}
	if got := f.SchemaCall(); got != `t.String("status", 20).Default("draft").Index()` {
		t.Fatalf("schema: %s", got)
	}
	if f.InputType() != "*string" || f.GoType() != "string" || f.GoDefault() != `"draft"` {
		t.Fatalf("types: %s %s %s", f.InputType(), f.GoType(), f.GoDefault())
	}
	if f.ValidateTag() != ` validate:"omitempty,max=20"` {
		t.Fatalf("validate: %s", f.ValidateTag())
	}

	f, _ = ParseField("author_id:foreign=users:nullable")
	if got := f.SchemaCall(); got != `t.ForeignID("author_id").Nullable().Constrained("users").NullOnDelete()` {
		t.Fatalf("foreign: %s", got)
	}
	if f.GoType() != "*int64" {
		t.Fatalf("foreign type: %s", f.GoType())
	}

	f, _ = ParseField("title")
	if f.Type != "string" || !f.Required() {
		t.Fatalf("default type: %+v", f)
	}

	for _, bad := range []string{"x:nope", "author:foreign", "body:text:default=x", "a:string:weird", "9lives:string"} {
		if _, err := ParseField(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
	if _, err := ParseFields([]string{"id:int"}); err == nil {
		t.Error("id should be rejected")
	}
}

func TestAddToList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "modules.go")
	src := "package modules\n\nimport (\n\t\"github.com/kazemmdev/gok\"\n)\n\nvar All = []gok.Module{}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"post", "user", "post"} {
		if _, err := AddToList(path, "All", m+".Module", "example.com/app/modules/"+m); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(path)
	want := `package modules

import (
	"github.com/kazemmdev/gok"

	"example.com/app/modules/post"
	"example.com/app/modules/user"
)

var All = []gok.Module{
	post.Module,
	user.Module,
}
`
	if string(got) != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestMakeModelRefusesOverwrite(t *testing.T) {
	root := t.TempDir()
	w, err := NewProject(NewOptions{Dir: root, Name: "svc", Module: "example.com/svc", DB: "sqlite", Port: 8080})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Created) == 0 {
		t.Fatal("nothing written")
	}
	p := &Project{Root: root, Module: "example.com/svc"}
	o := ModelOptions{Name: "Post", Fields: []Field{{Name: "title", GoName: "Title", Type: "string"}}}
	o.All()
	if _, err := MakeModel(p, o); err != nil {
		t.Fatal(err)
	}
	if _, err := MakeModel(p, o); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("second run should refuse, got %v", err)
	}
	mods, _ := os.ReadFile(filepath.Join(root, "modules", "modules.go"))
	if strings.Count(string(mods), "post.Module") != 1 {
		t.Fatalf("module registered twice:\n%s", mods)
	}
}

func TestNewProjectDrivers(t *testing.T) {
	for _, name := range DriverNames {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if _, err := NewProject(NewOptions{Dir: root, Name: "my-svc", Module: "example.com/svc", DB: name, Port: 8080, Docker: true}); err != nil {
				t.Fatal(err)
			}
			read := func(p string) string {
				b, err := os.ReadFile(filepath.Join(root, p))
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			drv := Drivers[name]
			if app := read("bootstrap/app.go"); !strings.Contains(app, "[]db.Driver{"+drv.Var+"}") || !strings.Contains(app, "Database:   config.Database") {
				t.Fatalf("bootstrap/app.go:\n%s", app)
			}
			if env := read(".env"); !strings.Contains(env, "DB_CONNECTION="+name+"\n") {
				t.Fatalf(".env:\n%s", env)
			}
			if cfg := read("config/database.go"); !strings.Contains(cfg, `env.String("DB_CONNECTION", "`+name+`")`) || !strings.Contains(cfg, `"my_svc"`) {
				t.Fatalf("config/database.go:\n%s", cfg)
			}
			compose := read("docker-compose.yml")
			if drv.Server() != strings.Contains(compose, "DB_HOST: db") || (drv.Server() && !strings.Contains(compose, "image: "+drv.Image)) {
				t.Fatalf("docker-compose.yml:\n%s", compose)
			}
		})
	}
	if _, err := NewProject(NewOptions{Dir: t.TempDir(), Name: "x", DB: "oracle"}); err == nil {
		t.Fatal("unknown driver accepted")
	}
}

func TestMakeAuth(t *testing.T) {
	root := t.TempDir()
	w, err := NewProject(NewOptions{Dir: root, Name: "svc", Module: "example.com/svc", DB: "sqlite", Port: 8080, Auth: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(w.Created, "\n"), filepath.Join("modules", "user", "actions.go")) {
		t.Fatalf("no user module in %v", w.Created)
	}
	p := &Project{Root: root, Module: "example.com/svc"}
	if _, err := MakeAuth(p, false); err == nil {
		t.Fatal("second run should refuse")
	}
	if _, err := MakeAuth(p, true); err != nil {
		t.Fatal(err)
	}
	mods, _ := os.ReadFile(filepath.Join(root, "modules", "modules.go"))
	migs, _ := filepath.Glob(filepath.Join(root, "database", "migrations", "*_create_users_table.go"))
	if strings.Count(string(mods), "user.Module") != 1 || len(migs) != 1 {
		t.Fatalf("registered twice:\n%s\n%v", mods, migs)
	}
}

// The service AI setup writes a module's tests first, then runs make:model -m -c,
// which must build the rest of the module around the existing test file.
func TestMakeModelAroundTestsWrittenFirst(t *testing.T) {
	root := t.TempDir()
	if _, err := NewProject(NewOptions{Dir: root, Name: "svc", Module: "example.com/svc", DB: "sqlite", Port: 8080, AI: true}); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]string{
		".claude/commands/task.md":    "Tests first (red)",
		".claude/agents/tester.md":    "Red: before the code exists",
		".claude/agents/builder.md":   "make:model <Name> <fields...> -m -c",
		"docs/06-testing.md":          "make:model <Name> <fields...> -m -c",
		".claude/skills/gok/SKILL.md": "-m -c",
	} {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Fatalf("%s does not describe the test-first flow (want %q)", f, want)
		}
	}

	test := filepath.Join(root, "modules", "post", "post_test.go")
	written := []byte("package post_test\n\n// written first\n")
	if err := os.MkdirAll(filepath.Dir(test), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(test, written, 0o644); err != nil {
		t.Fatal(err)
	}

	p := &Project{Root: root, Module: "example.com/svc"}
	o := ModelOptions{Name: "Post", Fields: []Field{{Name: "title", GoName: "Title", Type: "string"}}, Migration: true, Handler: true}
	if _, err := MakeModel(p, o); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(test); string(got) != string(written) {
		t.Fatalf("test file changed:\n%s", got)
	}
	for _, f := range []string{"model.go", "dto.go", "actions.go", "handler.go", "module.go"} {
		if _, err := os.Stat(filepath.Join(root, "modules", "post", f)); err != nil {
			t.Fatal(err)
		}
	}
	mods, _ := os.ReadFile(filepath.Join(root, "modules", "modules.go"))
	migs, _ := os.ReadFile(filepath.Join(root, "database", "migrations", "migrations.go"))
	if !strings.Contains(string(mods), "post.Module") || !strings.Contains(string(migs), "createPostsTable") {
		t.Fatalf("not registered:\n%s\n%s", mods, migs)
	}
}
