// Command gok is the installer and code generator for gok services.
//
//	go install github.com/kazemmdev/gok/cmd/gok@latest
//	gok new blog
//	cd blog && gok make:module Post title:string body:text && gok migrate && gok serve
//
// Commands it does not know (migrate, serve, route:list, your own...) are
// passed to the service itself with `go run . <command>`.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/internal/banner"
	"github.com/kazemmdev/gok/internal/gen"
	"github.com/kazemmdev/gok/internal/hook"
)

const usage = `The Go framework for JSON API microservices

Create a service
  gok new <name> [--module=path] [--db=sqlite|mysql|mariadb|pgsql] [--port=8080]
                 [--auth|--no-auth] [--docker|--no-docker] [--ai|--no-ai] [--git|--no-git]
                 [--in=<monorepo dir>] [--gok-path=<local gok checkout>] [-y]

Generate code (inside a service)
  gok make:module <Name> [field...] [--db=conn]       model, dto, actions, errors, handler,
                                                       module, test and migration; registers them
  gok make:model <Name> [field...] [-m] [-d] [-a] [-c] [-t] [--all] [--db=conn]
                    -m migration  -d dto  -a actions+errors  -c handler+module  -t test
  gok make:migration <name> [field...] [--db=conn]    create_posts_table, add_slug_to_posts_table
  gok make:action <Model> <Verb>                       e.g. gok make:action Post Publish
  gok make:command <name> [--description=...]          e.g. report:send
  gok make:seeder <Name>
  gok make:middleware <Name>
  gok make:auth                                        user module: register, login, me with JWT
  gok stub:publish                                     copy the stubs into ./stubs to customise them
  Every make command accepts --force to overwrite.

Fields: name:type[:modifier...]
  types      string[=len] text int bigint bool decimal[=p,s] float timestamp date json uuid foreign[=table]
  modifiers  nullable unique index default=value

AI setup (inside a service)
  gok ai:update [--force]                              refresh gok's agents, commands and skills;
                                                       files you changed are kept unless --force
  gok ai:guard | ai:report                             Claude Code hooks, called from .claude/settings.json

Run the service's own commands (proxied to ` + "`go run .`" + `)
  gok serve | migrate | migrate:rollback [--step=N] | migrate:fresh [--seed] | migrate:status
  gok db:seed [--class=Name] | route:list | key:generate | list

Other
  gok version | help
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gok:", err)
		os.Exit(1)
	}
}

func run(argv []string) error {
	if len(argv) == 0 || argv[0] == "help" || argv[0] == "-h" || argv[0] == "--help" {
		banner.Print(os.Stdout, gok.Version)
		fmt.Print(usage)
		return nil
	}
	cmd, rest := argv[0], argv[1:]
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println(gok.VersionString())
		return nil
	case "new":
		return newCommand(rest)
	case "ai:update":
		return aiUpdateCommand(rest)
	case "ai:guard":
		return hook.RunGuard(os.Stdin, os.Stdout)
	case "ai:report":
		return hook.RunReport(os.Stdin, os.Stdout)
	}
	if strings.HasPrefix(cmd, "make:") || cmd == "stub:publish" {
		return makeCommand(cmd, rest)
	}
	return proxy(argv)
}

func makeCommand(cmd string, argv []string) error {
	a := parseArgs(argv, "db", "description")
	p, err := gen.FindProject(".")
	if err != nil {
		return err
	}
	force := a.bool("force")
	need := func(n int, what string) error {
		if len(a.pos) < n {
			return fmt.Errorf("%s needs %s", cmd, what)
		}
		return nil
	}
	var w *gen.Writer
	switch cmd {
	case "make:module", "make:model":
		if err := need(1, "a name, e.g. Post"); err != nil {
			return err
		}
		fields, err := gen.ParseFields(a.pos[1:])
		if err != nil {
			return err
		}
		o := gen.ModelOptions{Name: a.pos[0], Fields: fields, Connection: a.value("db"), Force: force}
		if cmd == "make:module" || a.bool("all") {
			o.All()
		} else {
			o.Migration, o.DTO, o.Actions, o.Handler, o.Test = a.bool("m", "migration"), a.bool("d", "dto"), a.bool("a", "actions"), a.bool("c", "handler"), a.bool("t", "test")
		}
		w, err = gen.MakeModel(p, o)
		if err != nil && w == nil {
			return err
		}
		report(w)
		return err
	case "make:migration":
		if err := need(1, "a name, e.g. create_posts_table"); err != nil {
			return err
		}
		fields, err := gen.ParseFields(a.pos[1:])
		if err != nil {
			return err
		}
		w, err = gen.MakeMigration(p, a.pos[0], fields, a.value("db"), force)
		if err != nil && w == nil {
			return err
		}
		report(w)
		return err
	case "make:action":
		if err := need(2, "a model and a verb, e.g. Post Publish"); err != nil {
			return err
		}
		w, err = gen.MakeAction(p, a.pos[0], a.pos[1], force)
	case "make:command":
		if err := need(1, "a name, e.g. report:send"); err != nil {
			return err
		}
		w, err = gen.MakeCommand(p, a.pos[0], a.value("description"), force)
	case "make:seeder":
		if err := need(1, "a name, e.g. PostSeeder"); err != nil {
			return err
		}
		w, err = gen.MakeSeeder(p, a.pos[0], force)
	case "make:middleware":
		if err := need(1, "a name, e.g. RequireAdmin"); err != nil {
			return err
		}
		w, err = gen.MakeMiddleware(p, a.pos[0], force)
	case "make:auth":
		w, err = gen.MakeAuth(p, force)
	case "stub:publish":
		w, err = gen.PublishStubs(p, force)
	default:
		return fmt.Errorf("unknown command %q (run `gok help`)", cmd)
	}
	if w != nil {
		report(w)
	}
	return err
}

func aiUpdateCommand(argv []string) error {
	a := parseArgs(argv)
	p, err := gen.FindProject(".")
	if err != nil {
		return err
	}
	r, err := gen.UpdateAI(p.Root, a.bool("force"))
	if r != nil {
		for _, l := range []struct {
			verb  string
			paths []string
		}{{"created", r.Created}, {"updated", r.Updated}, {"removed", r.Removed}} {
			for _, f := range l.paths {
				fmt.Println(" ", l.verb, f)
			}
		}
		for _, f := range r.Kept {
			fmt.Println("  kept   ", f, "(changed in this service; --force replaces it)")
		}
		for _, f := range r.Skipped {
			fmt.Println("  skipped", f, "(deleted in this service; --force brings it back)")
		}
		if len(r.Created)+len(r.Updated)+len(r.Removed) == 0 && err == nil {
			fmt.Printf("  nothing to update: %d files match gok %s\n", r.Unchanged, gok.Version)
		}
	}
	return err
}

func report(w *gen.Writer) {
	if w == nil {
		return
	}
	for _, f := range w.Created {
		fmt.Println("  created", f)
	}
	for _, f := range w.Updated {
		fmt.Println("  updated", f)
	}
}

// proxy runs `go run . <args>` in the service root, so `gok migrate` works
// from anywhere inside the service.
func proxy(argv []string) error {
	p, err := gen.FindProject(".")
	if err != nil {
		return fmt.Errorf("unknown command %q outside a service (run `gok help`)", argv[0])
	}
	c := exec.Command("go", append([]string{"run", "."}, argv...)...)
	c.Dir = p.Root
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			os.Exit(ee.ExitCode())
		}
		return err
	}
	return nil
}
