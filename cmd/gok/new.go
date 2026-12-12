package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/kazemmdev/gok/internal/gen"
)

func newCommand(argv []string) error {
	a := parseArgs(argv, "module", "db", "port", "in", "gok-path")
	if len(a.pos) < 1 {
		return errors.New("usage: gok new <name> (see `gok help`)")
	}
	ask := newPrompter(a.bool("y", "yes"))
	target := a.pos[0]
	name := filepath.Base(target)

	parent := ""
	if a.has("in") {
		parent = a.value("in")
		target = filepath.Join(parent, name)
	}
	fmt.Printf("Creating gok service %q\n", name)

	module := a.value("module")
	if module == "" {
		module = ask.ask("Go module path", name)
	}
	db := a.value("db")
	if db == "" {
		db = ask.choose("Database driver", gen.DriverNames, "sqlite")
	}
	port := 8080
	if p := a.value("port"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			return fmt.Errorf("--port: %w", err)
		}
		port = n
	} else if n, err := strconv.Atoi(ask.ask("HTTP port", "8080")); err == nil {
		port = n
	}
	auth := yesNo(a, "auth", func() bool { return ask.confirm("Add the user module (register, login, JWT)?", true) })
	docker := yesNo(a, "docker", func() bool { return ask.confirm("Add Dockerfile and docker-compose.yml?", true) })
	withAI := yesNo(a, "ai", func() bool {
		return ask.confirm("Add the Claude Code AI setup (CLAUDE.md, agents, /bootstrap planner)?", true)
	})
	git := yesNo(a, "git", func() bool { return ask.confirm("Initialise a git repository?", parent == "") })

	gokPath := a.value("gok-path")
	if gokPath == "" {
		gokPath = os.Getenv("GOK_PATH")
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if gokPath != "" {
		// A relative --gok-path is given from where you run the command; keep it
		// relative (to the service) so the checkout stays portable.
		gokAbs, err := filepath.Abs(gokPath)
		if err != nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(gokAbs, "go.mod")); err != nil {
			return fmt.Errorf("--gok-path %s: no go.mod there", gokPath)
		}
		gokPath = gokAbs
		if !filepath.IsAbs(a.value("gok-path")) && a.value("gok-path") != "" {
			if rel, err := filepath.Rel(abs, gokAbs); err == nil {
				gokPath = rel
			}
		}
	}
	w, err := gen.NewProject(gen.NewOptions{
		Dir: abs, Name: name, Module: module, DB: db, Port: port,
		Docker: docker, AI: withAI, Auth: auth, GokPath: gokPath,
	})
	if err != nil {
		return err
	}
	fmt.Printf("  wrote %d files into %s\n", len(w.Created), target)

	if err := runIn(abs, "go", "mod", "tidy"); err != nil {
		fmt.Println("  ! `go mod tidy` failed. To use a local gok checkout, rerun with --gok-path=<your gok checkout> or set GOK_PATH.")
	}
	if git {
		if err := runIn(abs, "git", "init", "-q"); err == nil && withAI {
			_ = runIn(abs, "git", "config", "core.hooksPath", ".githooks")
		}
	}
	if parent != "" {
		if err := addToMonorepo(parent, name, port, docker, gen.Drivers[db]); err != nil {
			fmt.Println("  !", err)
		}
	}

	fmt.Printf("\nDone. Next:\n  cd %s\n", target)
	fmt.Println("  gok make:module Post title:string body:text:nullable")
	fmt.Println("  gok migrate && gok serve")
	if withAI {
		fmt.Println("  claude, then /bootstrap   (connect GitHub, interview, plan as milestones and issues)")
	}
	return nil
}

// yesNo reads --x / --no-x, falling back to a prompt.
func yesNo(a args, name string, prompt func() bool) bool {
	switch {
	case a.has("no-" + name):
		return false
	case a.has(name):
		return a.bool(name)
	}
	return prompt()
}

func runIn(dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return c.Run()
}

// addToMonorepo adds the service to parent/go.work and parent/docker-compose.yml.
func addToMonorepo(parent, name string, port int, docker bool, drv gen.Driver) error {
	work := filepath.Join(parent, "go.work")
	if _, err := os.Stat(work); errors.Is(err, os.ErrNotExist) {
		if err := runIn(parent, "go", "work", "init"); err != nil {
			return fmt.Errorf("go work init: %w", err)
		}
	}
	if err := runIn(parent, "go", "work", "use", "./"+name); err != nil {
		return fmt.Errorf("go work use: %w", err)
	}
	fmt.Println("  added ./" + name + " to go.work")
	if !docker {
		return nil
	}
	dbName := regexp.MustCompile(`[^a-z0-9_]`).ReplaceAllString(strings.ToLower(name), "_")
	dbHost := name + "-db"
	block := gen.ComposeService(name, "./"+name, port, drv, dbHost, dbName)
	if drv.Server() { // one database server per service: services never share data
		block += "\n" + gen.DatabaseService(drv, dbHost, dbName, "./"+name+"/storage/"+drv.Name)
	}
	compose := filepath.Join(parent, "docker-compose.yml")
	data, err := os.ReadFile(compose)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("  created docker-compose.yml with", name)
		return os.WriteFile(compose, []byte("services:\n"+block+"\n"), 0o644)
	}
	if err != nil {
		return err
	}
	if lastTopLevelKey(string(data)) != "services" {
		return fmt.Errorf("add this to the services: section of %s by hand:\n%s", compose, block)
	}
	s := strings.TrimRight(string(data), "\n") + "\n" + block + "\n"
	fmt.Println("  added", name, "to docker-compose.yml")
	return os.WriteFile(compose, []byte(s), 0o644)
}

func lastTopLevelKey(yaml string) string {
	key := ""
	for _, line := range strings.Split(yaml, "\n") {
		if line != "" && line[0] != ' ' && line[0] != '#' && strings.HasSuffix(strings.TrimSpace(line), ":") {
			key = strings.TrimSuffix(strings.TrimSpace(line), ":")
		}
	}
	return key
}
