package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const own = "feat/12-cancel-order"

func onBranch(name string) func(string) string { return func(string) string { return name } }

func TestGuardAllows(t *testing.T) {
	for _, cmd := range []string{
		"git status --short && git log --oneline -5",
		"git push",
		"git push -u origin HEAD",
		"git push -u origin " + own + " 2>&1 | tail -3",
		"git push origin HEAD:refs/heads/" + own,
		"cd .claude/worktrees/12 && git push -u origin " + own,
		"git commit -m 'feat(order): cancel (#12)'",
		"git commit -am \"never pass --no-verify or gh pr merge\"",
		"git commit -m '--no-verify'",
		"git commit -F - <<'EOF'\nfeat: x\n\ngit push origin main\nEOF",
		"git merge --no-edit origin/main",
		"git config --get core.hooksPath",
		"git config core.hooksPath .githooks",
		"gh pr create --draft --title 'Cancel' --body-file - <<'EOF'\nCloses #12. Do not gh pr merge; it's fine\nEOF",
		"gh pr view 12 --json state",
		"gh issue comment 12 --body 'pr merge comes later'",
		"gh api repos/{owner}/{repo}/milestones -f title=v0.2.0",
		"gh api repos/{owner}/{repo}/issues/3/sub_issues -F sub_issue_id=9",
		"gh api repos/{owner}/{repo}/pulls/12/merge",
		"echo 'git push origin main'",
		"grep -rn 'git push' docs # git push origin main",
		"timeout 60 go test ./...",
		"bash scripts/check.sh",
	} {
		if why := Guard(cmd, onBranch(own)); why != "" {
			t.Errorf("blocked %q: %s", cmd, why)
		}
	}
}

func TestGuardBlocks(t *testing.T) {
	for _, cmd := range []string{
		"git push origin main",
		"git -C . push origin main",
		"git -c push.default=current push origin HEAD:main",
		"/usr/bin/git push origin main",
		"GIT_TRACE=1 git push origin main",
		"env A=1 git push origin main",
		"timeout 30 git push origin main",
		"echo ok; git push origin main",
		"(git push origin main)",
		"if true; then git push origin main; fi",
		"echo $(git push origin main)",
		"echo \"`git push origin main`\"",
		"bash -c 'git push origin main'",
		"bash -lc \"git push origin main\"",
		"eval git push origin main",
		"echo main | xargs git push origin",
		"git \\\n  push origin main",
		"git push 'origin' \"main\"",
		"git push origin feat/99-other",
		"git push origin " + own + " main",
		"git push origin :" + own,
		"git push origin +" + own,
		"git push --force origin " + own,
		"git push -f",
		"git push --force-with-lease",
		"git push --delete origin " + own,
		"git push --all",
		"git push upstream " + own,
		"git push origin v1.0.0",
		"cd ../.. && git push origin HEAD",
		"git $CMD origin main",
		"git commit --no-verify -m x",
		"git commit -m x --no-verify",
		"git commit -m x --no-veri",
		"git commit -nm x",
		"git commit -an -m x",
		"git merge --no-verify origin/main",
		"git -c core.hooksPath=/dev/null commit -m x",
		"git config core.hooksPath /dev/null",
		"git config --unset core.hooksPath",
		"git -c alias.p=push p origin main",
		"gh pr create --title x --body y",
		"gh pr merge 12 --squash",
		"gh -R me/app pr merge 12",
		"gh pr --repo me/app merge 12",
		"gh api -X PUT repos/me/app/pulls/12/merge",
		"gh api repos/me/app/pulls/12/merge --method=PUT",
		"gh api repos/me/app/merges -f base=main -f head=x",
		"gh api -XPATCH repos/me/app/git/refs/heads/main -f sha=1",
		"gh api -X PUT repos/me/app/contents/a.txt -f message=x",
		"gh api graphql -f query='mutation { mergePullRequest(input: {}) { clientMutationId } }'",
		"gh api graphql --input q.json",
	} {
		if Guard(cmd, onBranch(own)) == "" {
			t.Errorf("allowed %q", cmd)
		}
	}
	if Guard("git push", onBranch("main")) == "" {
		t.Error("allowed a plain push on main")
	}
}

const good = "Done.\n\n```report\n" + `{"worker":"builder","issue":12,"did":["a.go: x"],
"decisions":[{"choice":"409","why":"others do","alternatives":["422"]}],
"evidence":[{"acceptance":"Short stock is refused","test":"TestShort"}]}` + "\n```\n"

func TestCheckReport(t *testing.T) {
	if why := CheckReport("builder", good); why != "" {
		t.Errorf("complete report refused: %s", why)
	}
	settled := strings.Replace(good, `[{"choice":"409","why":"others do","alternatives":["422"]}]`, "[]", 1)
	if why := CheckReport("builder", settled); why != "" {
		t.Errorf("no decisions is a valid answer: %s", why)
	}
	asking := "```report\n" + `{"worker":"builder","issue":12,"did":[],"decisions":[],"evidence":[],"blocked":"Refund or refuse?"}` + "\n```"
	if why := CheckReport("builder", asking); why != "" {
		t.Errorf("a worker may stop to ask: %s", why)
	}
	for name, c := range map[string][2]string{
		"no block":        {"All done, tests pass.", "missing"},
		"open block":      {"```report\n{}", "not closed"},
		"bad JSON":        {"```report\n{oops}\n```", "not valid JSON"},
		"wrong worker":    {strings.Replace(good, `"builder"`, `"me"`, 1), "worker must be"},
		"no decisions":    {strings.Replace(good, `"decisions"`, `"other"`, 1), "decisions is missing"},
		"no alternatives": {strings.Replace(good, `["422"]`, `[]`, 1), "decision 1"},
		"no evidence":     {strings.Replace(good, `"evidence"`, `"other"`, 1), "evidence"},
	} {
		if why := CheckReport("builder", c[0]); !strings.Contains(why, c[1]) {
			t.Errorf("%s: got %q, want %q", name, why, c[1])
		}
	}
}

func run(t *testing.T, f func(r *bytes.Reader, w *bytes.Buffer) error, in map[string]any) string {
	t.Helper()
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := f(bytes.NewReader(b), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestHooksSpeakClaudeCode(t *testing.T) {
	guard := func(r *bytes.Reader, w *bytes.Buffer) error { return RunGuard(r, w) }
	report := func(r *bytes.Reader, w *bytes.Buffer) error { return RunReport(r, w) }
	bash := func(cmd string) map[string]any {
		return map[string]any{"tool_name": "Bash", "cwd": t.TempDir(), "tool_input": map[string]any{"command": cmd}}
	}
	if out := run(t, guard, bash("git push origin main")); !strings.Contains(out, `"permissionDecision":"deny"`) {
		t.Errorf("push to main: %q", out)
	}
	if out := run(t, guard, bash("ls")); out != "" {
		t.Errorf("ls: %q", out)
	}
	if err := RunGuard(strings.NewReader("not json"), &bytes.Buffer{}); err == nil {
		t.Error("bad input must be an error, so the hook blocks")
	}

	stop := map[string]any{"hook_event_name": "SubagentStop", "agent_type": "builder", "last_assistant_message": "done"}
	if out := run(t, report, stop); !strings.Contains(out, `"decision":"block"`) {
		t.Errorf("missing report: %q", out)
	}
	stop["stop_hook_active"] = true
	if out := run(t, report, stop); out != "" {
		t.Errorf("asked twice: %q", out)
	}
	delete(stop, "stop_hook_active")
	transcript := filepath.Join(t.TempDir(), "a.jsonl")
	if err := os.WriteFile(transcript, []byte(`{"type":"tool_use","name":"SubagentHandback"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	stop["agent_transcript_path"] = transcript
	if out := run(t, report, stop); out != "" {
		t.Errorf("report already handed back: %q", out)
	}
	stop["agent_type"], stop["agent_transcript_path"] = "reviewer", ""
	if out := run(t, report, stop); out != "" {
		t.Errorf("reviewer has no such report: %q", out)
	}
	hand := map[string]any{"hook_event_name": "PreToolUse", "tool_name": "SubagentHandback", "agent_type": "tester", "tool_input": map[string]any{"message": "done"}}
	if out := run(t, report, hand); !strings.Contains(out, `"deny"`) {
		t.Errorf("hand-back without a report: %q", out)
	}
}
