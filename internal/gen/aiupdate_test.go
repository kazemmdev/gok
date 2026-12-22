package gen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kazemmdev/gok/ai"
)

func newAIService(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := NewProject(NewOptions{Dir: root, Name: "svc", Module: "example.com/svc", DB: "sqlite", Port: 8080, AI: true}); err != nil {
		t.Fatal(err)
	}
	return root
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The AI setup plans work in GitHub Issues, not state files, and /bootstrap
// connects GitHub before it interviews.
func TestAISetupUsesTheIssueTracker(t *testing.T) {
	root := newAIService(t)
	for _, gone := range []string{"docs/state", "docs/00-index.md", "docs/05-roadmap.md"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s should not exist", gone)
		}
	}
	for f, wants := range map[string][]string{
		".claude/commands/bootstrap.md":              {"command -v gh", "gh auth status", "gh repo create", "planner", "Delete this file"},
		".claude/commands/plan.md":                   {"planner", "AskUserQuestion", "milestone", "How to ask", "read it back"},
		".claude/agents/planner.md":                  {"new milestone", "Changes current work"},
		".claude/commands/task.md":                   {"gh issue view", "scribe", "gh pr create --draft", "Never merge"},
		"docs/agents/issue-tracker.md":               {"sub_issues", "P<n> · <Title>", "vMAJOR.MINOR.PATCH", "### How many issues", "### Writing an issue", "## Pull requests", "Closes #<n>"},
		".claude/skills/writing-for-agents/SKILL.md": {"name: writing-for-agents"},
		".claude/skills/writing-for-agents/LICENSE":  {"MIT"},
		"CLAUDE.md":             {"# CLAUDE.md — svc", "`sqlite`", "/plan", "writing-for-agents"},
		"docs/ai.md":            {"gok ai:update", "/bootstrap"},
		".claude/settings.json": {"Bash(gh issue create:*)", "Bash(gh repo create:*)", "gok ai:guard", "gok ai:report"},
	} {
		got := readFile(t, filepath.Join(root, f))
		for _, w := range wants {
			if !strings.Contains(got, w) {
				t.Errorf("%s: want %q", f, w)
			}
		}
	}
	var m AIManifest
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(root, ai.ManifestPath))), &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.Files[".claude/agents/planner.md"]; !ok {
		t.Fatalf("manifest misses planner.md: %v", m.Files)
	}
	for _, owned := range []string{"CLAUDE.md", ai.Bootstrap, "scripts/check.sh", ".claude/archive/overview.md"} {
		if _, ok := m.Files[owned]; ok {
			t.Errorf("manifest lists %s, which the service owns", owned)
		}
	}
}

func TestUpdateAI(t *testing.T) {
	root := newAIService(t)
	at := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }

	r, err := UpdateAI(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Created)+len(r.Updated)+len(r.Kept)+len(r.Skipped) != 0 || r.Unchanged == 0 {
		t.Fatalf("fresh service should be up to date: %+v", r)
	}

	// Simulate an older gok: it shipped other content for builder.md and a file
	// this version no longer has. The service changed reviewer.md, deleted
	// locate.md, and /bootstrap deleted itself.
	var m AIManifest
	_ = json.Unmarshal([]byte(readFile(t, at(ai.ManifestPath))), &m)
	old := []byte("old builder\n")
	m.Files[".claude/agents/builder.md"] = hashOf(old)
	m.Files[".claude/agents/retired.md"] = hashOf(old)
	b, _ := marshalManifest(m)
	for rel, content := range map[string][]byte{
		ai.ManifestPath:              b,
		".claude/agents/builder.md":  old,
		".claude/agents/retired.md":  old,
		".claude/agents/reviewer.md": []byte("our own reviewer\n"),
	} {
		if err := os.WriteFile(at(rel), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{".claude/agents/locate.md", ai.Bootstrap} {
		if err := os.Remove(at(rel)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(at("CLAUDE.md"), []byte("ours\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	r, err = UpdateAI(root, false)
	if err != nil {
		t.Fatal(err)
	}
	want := func(name string, got []string, rel string) {
		t.Helper()
		for _, g := range got {
			if g == rel {
				return
			}
		}
		t.Errorf("%s = %v, want %s in it", name, got, rel)
	}
	want("Updated", r.Updated, ".claude/agents/builder.md")
	want("Removed", r.Removed, ".claude/agents/retired.md")
	want("Kept", r.Kept, ".claude/agents/reviewer.md")
	want("Skipped", r.Skipped, ".claude/agents/locate.md")
	if got := readFile(t, at(".claude/agents/reviewer.md")); got != "our own reviewer\n" {
		t.Errorf("reviewer.md overwritten: %q", got)
	}
	if strings.Contains(readFile(t, at(".claude/agents/builder.md")), "old builder") {
		t.Error("builder.md not updated")
	}
	for _, rel := range []string{ai.Bootstrap, ".claude/agents/retired.md", ".claude/agents/locate.md"} {
		if _, err := os.Stat(at(rel)); err == nil {
			t.Errorf("%s should not exist", rel)
		}
	}
	if readFile(t, at("CLAUDE.md")) != "ours\n" {
		t.Error("CLAUDE.md was touched")
	}

	// A second run changes nothing; --force restores and overwrites.
	if r, _ = UpdateAI(root, false); len(r.Updated)+len(r.Created)+len(r.Removed) != 0 {
		t.Errorf("second run changed files: %+v", r)
	}
	if r, err = UpdateAI(root, true); err != nil {
		t.Fatal(err)
	}
	want("Updated", r.Updated, ".claude/agents/reviewer.md")
	want("Created", r.Created, ".claude/agents/locate.md")
	if _, err := os.Stat(at(ai.Bootstrap)); err == nil {
		t.Error("--force brought /bootstrap back")
	}
	if fi, err := os.Stat(at(".githooks/pre-commit")); err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Errorf("pre-commit not executable: %v %v", fi.Mode(), err)
	}
}

func TestUpdateAIWithoutSetup(t *testing.T) {
	if _, err := UpdateAI(t.TempDir(), false); err == nil || !strings.Contains(err.Error(), "no AI setup") {
		t.Fatalf("err = %v", err)
	}
}
