---
description: Orient at the start of a session, cheaply, from git and the issue tracker
allowed-tools: Bash(git log:*), Bash(git status:*), Bash(git branch:*), Bash(git describe:*), Bash(git config --get core.hooksPath), Bash(gh issue list:*), Bash(gh issue view:*), Bash(gh api:*)
---

Get oriented. Be frugal: a fresh session is meant to cost less than continuing an old one.

1. `git branch --show-current`, `git status --short`, `git log --oneline -5`,
   `git describe --tags --abbrev=0` (no tag yet is fine), `git config --get core.hooksPath`.
2. If the branch names an issue (`feat/12-…`, `fix/31-…`, `chore/40-…`), read that issue's
   title, milestone and **last comment** only: the comment holds the loose end from the
   previous session.
3. Otherwise, list the open milestones with their counts (`docs/agents/issue-tracker.md`
   § Commands). The current milestone is the lowest open version. In it, find the first
   open slice with no open blocker and no `human` label:
   `gh issue list --milestone "<version>" --state open --json number,title,labels,body`.

Then tell me, in under ten lines: version, branch, what's in progress (with the loose end if
there is one), and the next action: the in-progress issue, or else the first unblocked slice
of the current milestone. Issues labelled `human` are mine, not yours. If no milestone is
open, say so and suggest `/plan`.

Do not read `.claude/archive/`, ADRs or specs yet. `/task` loads what the chosen issue needs.

Say so in one line before anything else if `core.hooksPath` is not `.githooks`: commits are
not gated until `bash scripts/setup-hooks.sh` runs.
