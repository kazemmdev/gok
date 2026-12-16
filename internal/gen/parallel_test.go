package gen

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kazemmdev/gok/ai"
)

// TestParallelScript runs two issues side by side the way two /task sessions do.
func TestParallelScript(t *testing.T) {
	for _, bin := range []string{"bash", "git"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is not installed")
		}
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run := func(dir, name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return string(out)
	}
	write := func(dir, rel, body string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	parallel := func(dir string, args ...string) string {
		t.Helper()
		return run(dir, "bash", append([]string{"scripts/parallel.sh"}, args...)...)
	}
	has := func(out, want string) {
		t.Helper()
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	commit := func(dir, msg string) {
		t.Helper()
		run(dir, "git", "add", ".")
		run(dir, "git", "commit", "-qm", msg)
	}

	script, err := fs.ReadFile(ai.FS, "files/scripts/parallel.sh")
	if err != nil {
		t.Fatal(err)
	}
	write(root, "scripts/parallel.sh", string(script))
	write(root, "list.txt", "all\n")
	write(root, ".gitignore", ".env\n")
	write(root, ".env", "HTTP_PORT=8000\n")
	run(root, "git", "init", "-q", "-b", "main")
	commit(root, "base")
	has(parallel(root), "no other issue in flight")

	// Two issues start; neither shows in the main checkout.
	ten, twelve := filepath.Join(root, ".claude/worktrees/10"), filepath.Join(root, ".claude/worktrees/12")
	has(parallel(root, "start", "feat/10-orders"), "new: feat/10-orders from main\n"+ten)
	has(parallel(root, "start", "feat/12-billing"), twelve)
	has(parallel(root, "start", "feat/10-other-words"), "existing: feat/10-orders\n"+ten)
	if out := run(root, "git", "status", "--porcelain"); out != "" {
		t.Fatalf("main checkout is dirty:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(ten, ".env")); err != nil {
		t.Fatal(err)
	}
	has(parallel(twelve), "feat/10-orders\n  worktree: "+ten+"\n  changes: none yet")

	// The VS Code window lists the main checkout and both tasks.
	workspace := func() string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, ".claude/worktrees/tasks.code-workspace"))
		if err != nil {
			t.Fatal(err)
		}
		var w struct{ Folders []struct{ Name, Path string } }
		if err := json.Unmarshal(b, &w); err != nil {
			t.Fatalf("%v\n%s", err, b)
		}
		var s []string
		for _, f := range w.Folders {
			s = append(s, f.Name+" = "+f.Path)
		}
		return strings.Join(s, "; ")
	}
	if got, want := workspace(), "main checkout = ../..; #10 orders = 10; #12 billing = 12"; got != want {
		t.Fatalf("workspace folders: got %q, want %q", got, want)
	}

	// Uncommitted work is visible to the other session.
	write(ten, "modules/order/model.go", "package order\n")
	has(parallel(twelve), "changes: modules/order/model.go")

	// Both add to the same list: predicted before either merges.
	write(ten, "list.txt", "all\norder\n")
	commit(ten, "feat: orders (#10)")
	write(twelve, "list.txt", "all\nbilling\n")
	commit(twelve, "feat: billing (#12)")
	has(parallel(twelve), "merge with HEAD: CONFLICT list.txt")

	// #10 is squash-merged: only its worktree is removed.
	run(root, "git", "merge", "-q", "--squash", "feat/10-orders")
	run(root, "git", "commit", "-qm", "feat: orders (#10)")
	has(parallel(twelve), "feat/10-orders: on main")
	has(parallel(root, "clean"), "removed "+ten)
	if _, err := os.Stat(ten); !os.IsNotExist(err) {
		t.Fatalf("worktree 10 is still there: %v", err)
	}
	if got, want := workspace(), "main checkout = ../..; #12 billing = 12"; got != want {
		t.Fatalf("workspace folders after clean: got %q, want %q", got, want)
	}
	if _, err := os.Stat(twelve); err != nil {
		t.Fatal(err)
	}
}
