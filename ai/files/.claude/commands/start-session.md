---
description: Orient at the start of a session, cheaply, from git and the issue tracker
allowed-tools: Bash(git log:*), Bash(git status:*), Bash(git branch:*), Bash(git describe:*), Bash(git config --get core.hooksPath), Bash(git fetch:*), Bash(git worktree:*), Bash(git merge-tree:*), Bash(git -C:*), Bash(gh issue list:*), Bash(gh issue view:*), Bash(gh pr list:*), Bash(gh api:*)
---

Get oriented. Be frugal: a fresh session is meant to cost less than continuing an old one.

1. `git branch --show-current`, `git status --short`, `git log --oneline -5`,
   `git describe --tags --abbrev=0` (no tag yet is fine), `git config --get core.hooksPath`,
   and the issues in flight (`docs/agents/issue-tracker.md` § Running in parallel).
2. For each issue in flight, and the one the current branch names (`feat/12-…`, `fix/31-…`,
   `chore/40-…`), read the title, state, milestone and **last comment** only: the comment holds
   the loose end from the previous session. An open pull request
   (`gh pr list --json number,title,headRefName,isDraft`) → it waits for my review.
3. List the open milestones with their counts (`docs/agents/issue-tracker.md`
   § Commands). The current milestone is the lowest open version. In it, find the first
   unblocked slice with no `human` label that is not in flight and overlaps nothing in flight
   (`issue-tracker.md` § Running in parallel):
   `gh issue list --milestone "<version>" --state open --json number,title,labels,body`.

Then tell me, in under ten lines: version, branch, what's in progress (with the loose end if
there is one), and the next action: the in-progress issue, or else the slice from step 3. List
the pull requests that wait for me, and any open phase whose slices are all closed. With an
issue in progress, name that slice as the one a second terminal can run. Issues labelled `human` are mine, not yours. If no milestone is
open, say so and suggest `/plan`.

Do not read `.claude/archive/`, ADRs or specs yet. `/task` loads what the chosen issue needs.

Say so in one line before anything else if `core.hooksPath` is not `.githooks`: commits are
not gated until `bash scripts/setup-hooks.sh` runs.
