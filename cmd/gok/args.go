package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type args struct {
	pos   []string
	flags map[string]string
}

// parseArgs accepts flags anywhere: -m, --force, --db=name, and "--db name"
// for the flags listed in valued.
func parseArgs(argv []string, valued ...string) args {
	a := args{flags: map[string]string{}}
	isValued := map[string]bool{}
	for _, v := range valued {
		isValued[v] = true
	}
	for i := 0; i < len(argv); i++ {
		s := argv[i]
		if !strings.HasPrefix(s, "-") || s == "-" {
			a.pos = append(a.pos, s)
			continue
		}
		key, val, hasVal := strings.Cut(strings.TrimLeft(s, "-"), "=")
		if !hasVal && isValued[key] && i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "-") {
			i++
			val, hasVal = argv[i], true
		}
		if !hasVal {
			val = "true"
		}
		a.flags[key] = val
	}
	return a
}

func (a args) value(key string) string { return a.flags[key] }

func (a args) has(key string) bool { _, ok := a.flags[key]; return ok }

// bool is true when any of the names is set (and not "false").
func (a args) bool(names ...string) bool {
	for _, n := range names {
		if v, ok := a.flags[n]; ok && v != "false" {
			return true
		}
	}
	return false
}

// prompter asks questions only when stdin is a terminal and -y was not given.
type prompter struct {
	on bool
	in *bufio.Reader
}

func newPrompter(skip bool) *prompter {
	fi, err := os.Stdin.Stat()
	interactive := err == nil && fi.Mode()&os.ModeCharDevice != 0
	return &prompter{on: interactive && !skip, in: bufio.NewReader(os.Stdin)}
}

func (p *prompter) ask(question, def string) string {
	if !p.on {
		return def
	}
	fmt.Printf("  %s [%s]: ", question, def)
	line, _ := p.in.ReadString('\n')
	if line = strings.TrimSpace(line); line != "" {
		return line
	}
	return def
}

func (p *prompter) choose(question string, options []string, def string) string {
	for {
		ans := p.ask(question+" ("+strings.Join(options, "/")+")", def)
		for _, o := range options {
			if strings.EqualFold(ans, o) {
				return o
			}
		}
		fmt.Println("  please answer one of:", strings.Join(options, ", "))
	}
}

func (p *prompter) confirm(question string, def bool) bool {
	d := "y"
	if !def {
		d = "n"
	}
	ans := strings.ToLower(p.ask(question+" (y/n)", d))
	return ans == "y" || ans == "yes"
}
