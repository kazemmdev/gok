package gen

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/ai"
	"github.com/kazemmdev/gok/skeleton"
)

// NewOptions describes a service to create.
type NewOptions struct {
	Dir     string // where to create it
	Name    string // service name (folder name)
	Module  string // go module path
	DB      string // driver of the default connection: sqlite, mysql, mariadb or pgsql
	Port    int
	Docker  bool
	AI      bool
	Auth    bool   // the user module: register, login, me (gok make:auth)
	GokPath string // local gok checkout for a replace directive ("" = use the published module)
}

type newData struct {
	NewOptions
	Driver         Driver // the default connection's driver
	DBName         string
	AppKey         string
	Date           string
	ComposeService string
}

// NewProject writes a new service into o.Dir. The folder must not exist or be empty.
func NewProject(o NewOptions) (*Writer, error) {
	if entries, err := os.ReadDir(o.Dir); err == nil && len(entries) > 0 {
		return nil, fmt.Errorf("%s already exists and is not empty", o.Dir)
	}
	drv, ok := Drivers[o.DB]
	if !ok {
		return nil, fmt.Errorf("--db must be one of %s, not %q", strings.Join(DriverNames, ", "), o.DB)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	d := newData{
		NewOptions: o,
		Driver:     drv,
		DBName:     regexp.MustCompile(`[^a-z0-9_]`).ReplaceAllString(strings.ToLower(o.Name), "_"),
		AppKey:     "base64:" + base64.StdEncoding.EncodeToString(key),
		Date:       time.Now().Format("2006-01-02"),
	}
	d.ComposeService = ComposeService(d.Name, ".", d.Port, drv, "db", d.DBName)
	if drv.Server() {
		d.ComposeService += "\n" + DatabaseService(drv, "db", d.DBName, "db-data") +
			fmt.Sprintf("\n    ports:\n      - \"%d:%d\"", drv.Port, drv.Port)
	}

	w := &Writer{Root: o.Dir}
	if err := writeTree(w, skeleton.FS, "files", d); err != nil {
		return nil, err
	}
	if o.Docker {
		if err := writeTree(w, skeleton.FS, "docker", d); err != nil {
			return nil, err
		}
	}
	if o.AI {
		if err := writeTree(w, ai.FS, "files", d); err != nil {
			return nil, err
		}
		manifest, err := newAIManifest()
		if err != nil {
			return nil, err
		}
		if err := w.Write(ai.ManifestPath, manifest); err != nil {
			return nil, err
		}
		for _, sh := range []string{"scripts/check.sh", "scripts/setup-hooks.sh", ".githooks/pre-commit"} {
			_ = os.Chmod(filepath.Join(o.Dir, sh), 0o755)
		}
	}

	// .env is .env.example with a fresh APP_KEY; it is git-ignored.
	example, err := os.ReadFile(filepath.Join(o.Dir, ".env.example"))
	if err != nil {
		return nil, err
	}
	env := strings.Replace(string(example), "APP_KEY=\n", "APP_KEY="+d.AppKey+"\n", 1)
	if err := w.Write(".env", []byte(env)); err != nil {
		return nil, err
	}

	if o.Auth {
		aw, err := MakeAuth(&Project{Root: o.Dir, Module: o.Module}, false)
		if err != nil {
			return nil, err
		}
		w.Created = append(w.Created, aw.Created...)
	}

	// The service uses the release this CLI came from. A CLI built from a
	// checkout has none, so `go mod tidy` adds the latest release.
	gomod := fmt.Sprintf("module %s\n\ngo 1.24\n", o.Module)
	switch {
	case o.GokPath != "":
		gomod += fmt.Sprintf("\nrequire github.com/kazemmdev/gok v0.0.0\n\nreplace github.com/kazemmdev/gok => %s\n", o.GokPath)
	case gok.IsRelease(gok.Version):
		gomod += fmt.Sprintf("\nrequire github.com/kazemmdev/gok %s\n", gok.Version)
	}
	if err := w.Write("go.mod", []byte(gomod)); err != nil {
		return nil, err
	}
	return w, nil
}

// writeTree renders every file under root of fsys into w; .tmpl files use [[ ]].
func writeTree(w *Writer, fsys fs.FS, root string, data any) error {
	return fs.WalkDir(fsys, root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		content, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, root+"/")
		if strings.HasSuffix(rel, ".tmpl") {
			rel = strings.TrimSuffix(rel, ".tmpl")
			tpl, err := template.New(path.Base(p)).Delims("[[", "]]").Parse(string(content))
			if err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			var buf bytes.Buffer
			if err := tpl.Execute(&buf, data); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			content = buf.Bytes()
		}
		if strings.HasSuffix(rel, ".go") {
			out, err := format.Source(content)
			if err != nil {
				return fmt.Errorf("%s: %w\n%s", p, err, content)
			}
			content = out
		}
		return w.Write(rel, content)
	})
}

// Driver describes a database driver for generated code and docker files.
type Driver struct {
	Name    string // value of DB_CONNECTION and ConnConfig.Driver
	Package string // gok/db/<Package>
	Var     string // Go expression for Options.Drivers
	Port    int    // default port; 0 for sqlite
	Image   string // docker image of its server
}

// Server reports whether the driver talks to a database server (not a file).
func (d Driver) Server() bool { return d.Port != 0 }

// Drivers are the drivers gok new can set up, by name.
var Drivers = map[string]Driver{
	"sqlite":  {Name: "sqlite", Package: "sqlite", Var: "sqlite.Driver"},
	"mysql":   {Name: "mysql", Package: "mysql", Var: "mysql.Driver", Port: 3306, Image: "mysql:8"},
	"mariadb": {Name: "mariadb", Package: "mysql", Var: "mysql.MariaDB", Port: 3306, Image: "mariadb:11"},
	"pgsql":   {Name: "pgsql", Package: "pgsql", Var: "pgsql.Driver", Port: 5432, Image: "postgres:17-alpine"},
}

// DriverNames lists Drivers in prompt order.
var DriverNames = []string{"sqlite", "mysql", "mariadb", "pgsql"}

// ComposeService is the docker-compose block for one service. context is the
// build folder relative to the compose file; dbHost is the compose service
// of its database server (unused for sqlite).
func ComposeService(name, context string, port int, drv Driver, dbHost, dbName string) string {
	local := func(p string) string { return "./" + path.Join(context, p) }
	var b strings.Builder
	fmt.Fprintf(&b, "  %s:\n    build: %s\n    env_file: %s\n", name, context, local(".env"))
	fmt.Fprintf(&b, "    ports:\n      - \"%d:8080\"\n", port)
	b.WriteString("    environment:\n      HTTP_PORT: \"8080\"\n")
	if drv.Server() {
		fmt.Fprintf(&b, "      DB_CONNECTION: %s\n      DB_HOST: %s\n      DB_PORT: \"%d\"\n", drv.Name, dbHost, drv.Port)
		fmt.Fprintf(&b, "      DB_DATABASE: %s\n      DB_USERNAME: %s\n      DB_PASSWORD: secret\n", dbName, dbName)
		fmt.Fprintf(&b, "    depends_on:\n      %s:\n        condition: service_healthy\n", dbHost)
	} else {
		fmt.Fprintf(&b, "    volumes:\n      - %s:/srv/storage\n", local("storage"))
	}
	return strings.TrimRight(b.String(), "\n")
}

// DatabaseService is a database server container owning one database, for a
// server driver (mysql, mariadb, pgsql). volume is a bind-mount path or a
// named volume for its data.
func DatabaseService(drv Driver, host, dbName, volume string) string {
	var env, data, check string
	switch drv.Name {
	case "pgsql":
		env = fmt.Sprintf("POSTGRES_DB: %s\n      POSTGRES_USER: %s\n      POSTGRES_PASSWORD: secret", dbName, dbName)
		data = "/var/lib/postgresql/data"
		check = fmt.Sprintf(`["CMD", "pg_isready", "-U", "%s", "-d", "%s"]`, dbName, dbName)
	case "mariadb":
		env = fmt.Sprintf("MARIADB_DATABASE: %s\n      MARIADB_USER: %s\n      MARIADB_PASSWORD: secret\n      MARIADB_ROOT_PASSWORD: secret", dbName, dbName)
		data = "/var/lib/mysql"
		check = `["CMD", "healthcheck.sh", "--connect", "--innodb_initialized"]`
	default:
		env = fmt.Sprintf("MYSQL_DATABASE: %s\n      MYSQL_USER: %s\n      MYSQL_PASSWORD: secret\n      MYSQL_ROOT_PASSWORD: secret", dbName, dbName)
		data = "/var/lib/mysql"
		check = `["CMD", "mysqladmin", "ping", "-h", "127.0.0.1", "-psecret"]`
	}
	return fmt.Sprintf(`  %s:
    image: %s
    environment:
      %s
    volumes:
      - %s:%s
    healthcheck:
      test: %s
      interval: 5s
      retries: 20`, host, drv.Image, env, volume, data, check)
}
