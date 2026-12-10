package gok

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/kazemmdev/gok/internal/banner"
)

// Command is a console command run as `./app <name> [args]`.
type Command interface {
	Name() string        // e.g. "report:send"
	Description() string // one line for `list`
	Run(ctx context.Context, app *App, args []string) error
}

// CommandFunc makes a Command from a function.
func CommandFunc(name, description string, run func(ctx context.Context, app *App, args []string) error) Command {
	return funcCommand{name, description, run}
}

type funcCommand struct {
	name, desc string
	run        func(context.Context, *App, []string) error
}

func (f funcCommand) Name() string        { return f.name }
func (f funcCommand) Description() string { return f.desc }
func (f funcCommand) Run(ctx context.Context, a *App, args []string) error {
	return f.run(ctx, a, args)
}

// Run is main(): it builds the app and runs the command in os.Args
// ("serve" when there is none), then exits.
func Run(opts Options) {
	if err := Main(context.Background(), opts, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// Main runs one command and returns its error instead of exiting.
func Main(ctx context.Context, opts Options, args []string) error {
	name := "serve"
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	cmds := map[string]Command{}
	for _, c := range append(builtins(), opts.Commands...) {
		cmds[c.Name()] = c
	}
	if name == "help" || name == "list" || name == "-h" || name == "--help" {
		printList(os.Stdout, cmds)
		return nil
	}
	if name == "--version" || name == "-v" {
		fmt.Println(VersionString())
		return nil
	}
	cmd, ok := cmds[name]
	if !ok {
		return fmt.Errorf("unknown command %q (run `list` to see them)", name)
	}
	if name == "key:generate" { // works without a valid config
		return cmd.Run(ctx, nil, args)
	}
	app, err := New(opts, ".")
	if err != nil {
		return err
	}
	defer app.Close()
	return cmd.Run(app.Context(ctx), app, args)
}

func printList(w io.Writer, cmds map[string]Command) {
	names := make([]string, 0, len(cmds))
	for n := range cmds {
		names = append(names, n)
	}
	sort.Strings(names)
	banner.Print(w, Version)
	fmt.Fprint(w, "Usage: <app> <command> [flags]\n\nCommands:\n")
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	for _, n := range names {
		fmt.Fprintf(tw, "  %s\t%s\n", n, cmds[n].Description())
	}
	tw.Flush()
}

func builtins() []Command {
	return []Command{
		CommandFunc("serve", "Start the HTTP server (default)", serve),
		CommandFunc("migrate", "Run pending migrations [--database=name] [--seed]", func(ctx context.Context, a *App, args []string) error {
			fs, conn := flags("migrate", args)
			seed := fs.Bool("seed", false, "run seeders afterwards")
			if err := fs.Parse(args); err != nil {
				return err
			}
			if err := a.Migrator().Migrate(ctx, *conn); err != nil {
				return err
			}
			if *seed {
				return runSeeders(ctx, a, "")
			}
			return nil
		}),
		CommandFunc("migrate:rollback", "Revert the last batch [--step=1] [--database=name]", func(ctx context.Context, a *App, args []string) error {
			fs, conn := flags("migrate:rollback", args)
			step := fs.Int("step", 1, "number of batches to revert")
			if err := fs.Parse(args); err != nil {
				return err
			}
			return a.Migrator().Rollback(ctx, *conn, *step)
		}),
		CommandFunc("migrate:reset", "Revert every migration [--database=name] [--force]", func(ctx context.Context, a *App, args []string) error {
			fs, conn := flags("migrate:reset", args)
			force := fs.Bool("force", false, "allow in production")
			if err := fs.Parse(args); err != nil {
				return err
			}
			if err := guardProduction(a, *force); err != nil {
				return err
			}
			return a.Migrator().Reset(ctx, *conn)
		}),
		CommandFunc("migrate:fresh", "Drop all tables and migrate again [--seed] [--database=name] [--force]", func(ctx context.Context, a *App, args []string) error {
			fs, conn := flags("migrate:fresh", args)
			seed := fs.Bool("seed", false, "run seeders afterwards")
			force := fs.Bool("force", false, "allow in production")
			if err := fs.Parse(args); err != nil {
				return err
			}
			if err := guardProduction(a, *force); err != nil {
				return err
			}
			if err := a.Migrator().Fresh(ctx, *conn); err != nil {
				return err
			}
			if *seed {
				return runSeeders(ctx, a, "")
			}
			return nil
		}),
		CommandFunc("migrate:status", "Show which migrations have run [--database=name]", func(ctx context.Context, a *App, args []string) error {
			fs, conn := flags("migrate:status", args)
			if err := fs.Parse(args); err != nil {
				return err
			}
			rows, err := a.Migrator().Status(ctx, *conn)
			if err != nil {
				return err
			}
			tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "CONNECTION\tMIGRATION\tBATCH")
			for _, r := range rows {
				batch := "pending"
				if r.Batch > 0 {
					batch = fmt.Sprint(r.Batch)
				}
				fmt.Fprintf(tw, "%s\t%s\t%s\n", r.Connection, r.Name, batch)
			}
			return tw.Flush()
		}),
		CommandFunc("db:seed", "Run seeders [--class=Name]", func(ctx context.Context, a *App, args []string) error {
			fs := flag.NewFlagSet("db:seed", flag.ContinueOnError)
			class := fs.String("class", "", "run only this seeder")
			if err := fs.Parse(args); err != nil {
				return err
			}
			return runSeeders(ctx, a, *class)
		}),
		CommandFunc("route:list", "List every HTTP route", func(ctx context.Context, a *App, args []string) error {
			tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "METHOD\tPATH")
			for _, r := range a.Router.Routes() {
				fmt.Fprintf(tw, "%s\t%s\n", r.Method, r.Path)
			}
			return tw.Flush()
		}),
		CommandFunc("key:generate", "Generate APP_KEY and write it to .env [--show]", keyGenerate),
	}
}

func flags(name string, args []string) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	conn := fs.String("database", "", "only this connection")
	return fs, conn
}

func guardProduction(a *App, force bool) error {
	if a.Config.App.IsProduction() && !force {
		return errors.New("APP_ENV=production: this deletes data; pass --force to continue")
	}
	return nil
}

func runSeeders(ctx context.Context, a *App, only string) error {
	ran := false
	for _, s := range a.Options.Seeders {
		if only != "" && s.Name != only {
			continue
		}
		fmt.Printf("  seeding  %s\n", s.Name)
		if err := s.Run(ctx); err != nil {
			return fmt.Errorf("seed %s: %w", s.Name, err)
		}
		ran = true
	}
	if only != "" && !ran {
		return fmt.Errorf("seeder %q not found", only)
	}
	return nil
}

func serve(ctx context.Context, a *App, args []string) error {
	srv := &http.Server{
		Addr:              a.Config.HTTP.Addr(),
		Handler:           a.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	if banner.IsTerminal(os.Stdout) {
		banner.Print(os.Stdout, Version)
	}
	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "app", a.Config.App.Name, "addr", srv.Addr, "env", a.Config.App.Env)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

var appKeyLine = regexp.MustCompile(`(?m)^APP_KEY=.*$`)

func keyGenerate(ctx context.Context, _ *App, args []string) error {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	key := "base64:" + base64.StdEncoding.EncodeToString(b)
	if len(args) > 0 && args[0] == "--show" {
		fmt.Println(key)
		return nil
	}
	path := filepath.Join(".", ".env")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read .env: %w", err)
	}
	s := string(data)
	if appKeyLine.MatchString(s) {
		s = appKeyLine.ReplaceAllLiteralString(s, "APP_KEY="+key)
	} else {
		s = strings.TrimRight(s, "\n") + "\nAPP_KEY=" + key + "\n"
	}
	if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
		return err
	}
	fmt.Println("APP_KEY set in .env")
	return nil
}
