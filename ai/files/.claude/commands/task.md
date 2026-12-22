---
description: Run one GitHub issue end to end — scope, worktree, build test-first, check, review, commit, draft pull request
argument-hint: "<issue number>"
allowed-tools: Read, Edit, Grep, Glob, Agent, AskUserQuestion, EnterWorktree, ExitWorktree, Bash(bash scripts/check.sh), Bash(git fetch:*), Bash(git worktree:*), Bash(git merge-tree:*), Bash(git -C:*), Bash(cp:*), Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*), Bash(git checkout:*), Bash(git push -u origin:*), Bash(git branch:*), Bash(gh issue view:*), Bash(gh issue list:*), Bash(gh pr create:*), Bash(gh pr view:*), Bash(gh pr list:*), Bash(gh pr edit:*), Bash(gh api:*), Bash(go test:*), Bash(go build:*), Bash(go vet:*)
---

Run issue `#$ARGUMENTS` all the way to a draft pull request, which I review and merge. With no argument, use the next action
`/start-session` would name, and say which issue you picked.

I may be watching the worktree in VS Code and editing it while you work. **A change you and your
agents did not make is mine**: keep it, build on it, and read a file again before editing it. If
it conflicts with the issue or fails a check, tell me and let me decide.

One task per session. At the end you tell me to `/clear`, however small the task turned out.

## 1. Read the ticket

`gh issue view <n> --comments`, and its parent `phase` issue if it has one. State the
title and milestone. If its branch already has a pull request, read that too
(`gh pr view <branch> --comments`): my comments there are what to change now.
Then read `.claude/INDEX.md`, `.claude/archive/overview.md`, the archive file named by the
`area:*` label, and only the ADRs that file or the ticket names. Nothing else yet.

## 2. Scope gate

Is the issue unblocked (`docs/agents/issue-tracker.md` § Commands, "Blocking"), in the current milestone, not
labelled `human`, and the work I asked for rather than a neighbour of it? If not, **stop and
say so**: what blocks it, and the unblocked alternative. Do not build a "small first piece"
of a blocked or later-milestone issue.

A product decision the issue leaves open: ask per `CLAUDE.md` § When to stop and ask, then
continue. A change of scope is `/plan`'s job, not this command's.

## 3. Worktree

Other terminals may be running other issues, so each issue is built in its own worktree.

1. If this session is still in another issue's worktree, `ExitWorktree` with `keep`.
2. `git fetch --prune origin`, then look for the issue's branch: `git branch -a --list '*/<n>-*'`
   and `git worktree list`.
   - No branch → `git worktree add --no-track -b <branch> .claude/worktrees/<n> origin/main`
     (`main` if the local one is ahead), the branch named per `CLAUDE.md` § Git.
   - A branch without a worktree → `git worktree add .claude/worktrees/<n> <branch>`.
   - A worktree → use it. If it has uncommitted files, another terminal may be on this issue:
     ask me before continuing.
3. A new worktree has no `.env`: `cp .env` into the same folder there, if this checkout has one.
4. `EnterWorktree` with that `path` (skip it if you are already there). In a monorepo, `cd` to
   the service's folder inside it. Every later step, agents included, works there.
5. **Overlap.** Compare this issue with every other issue in flight, per
   `docs/agents/issue-tracker.md` § Running in parallel. On an overlap, **stop**:
   name the issue and the shared path, and offer an issue that can run now. If the worktree is
   new, undo it: `ExitWorktree` with `keep`, `git worktree remove <path>`, `git branch -d <branch>`.

## 4. Verify the model

Done when every archive claim the code you will touch depends on has been checked against the
code. A stale claim gets fixed or recorded on the ticket before dependent code is written.

## 5. Build, test-first

Dispatch **`builder`** with the issue text, the docs you loaded, the files to touch, the
generator command the phase or the issue lists, any edits of mine so far, and the seams you expect it to
test at. Keep the `report` block it returns; § 10 copies it into the pull request. A `blocked`
report is a question: settle it with me, then dispatch again. Pick its model:

| The diff touches                                          | Model    |
| --------------------------------------------------------- | -------- |
| Migrations, `WhereRaw`/raw SQL, multi-connection data     | `opus`   |
| Auth, API keys, permissions middleware                    | `opus`   |
| Money, or anything else costly to get wrong               | `opus`   |
| Actions (business logic), new modules                     | `sonnet` |
| Handlers, DTOs, routes, validation tags                   | `sonnet` |
| Docs, seeders, config, `.env.example`                     | `haiku`  |

When a task spans rows, take the highest. For "where does X live", use **`locate`**.

## 6. Independent tests

Dispatch **`tester`** when the diff touches an item of `docs/agents/testing.md`
§ Required coverage. Otherwise skip it and say why. Keep its `report` block too.

## 7. Check

Run `bash scripts/check.sh` yourself. "builder ran it" and "it passes now" are different
claims. A failure goes back to `builder` and counts as a repair round.

## 8. Review

Dispatch **`reviewer`** on the diff with the issue number. Blocking findings go to `builder`,
then re-review. **At most two repair rounds.** After the second, stop and hand me what is
left, findings verbatim. Do not commit with blocking findings open.

## 9. Archive and ADR

If a rule future work must follow changed, edit the `.claude/archive/` file in this commit.
A new decision with alternatives is a new ADR in `docs/adr/`; ask me first.

## 10. Commit, push, draft pull request

Go on only when `check.sh` passes, no blocking finding is open and no question to me is
unanswered. I approve in the pull request, not here.

1. `git diff` once more. If files changed after the last review, repeat steps 7 and 8 first.
2. `git add` the relevant paths and commit with a conventional prefix and `(#<n>)` in the
   subject. The pre-commit hook runs `check.sh`; never pass `--no-verify`.
3. `git push -u origin <branch>`: this issue's branch and nothing else.
4. `gh pr create --draft`, title and body per `docs/agents/issue-tracker.md` § Pull requests.
   A pull request that exists gets `gh pr edit --body-file -` with the new decisions added.

**Never merge.** Merging is mine, and it closes the issue.

## 11. Record

Dispatch **`scribe`** with a factual summary: the issue number, the pull request, anything
half-finished, decisions I made, follow-ups and lessons (a lesson is something that would have
saved an hour, nothing smaller).

## 12. Stop

Test-merge each branch in flight (§ Running in parallel), then `ExitWorktree` with `keep`.

Tell me in a few lines: what was done, the pull request link, what is left open, and that it is
safe to `/clear`. To change something, I comment on the pull request and run `/task <n>` again. For each conflict with another branch, name the files and say: merge one
pull request, then run `/sync <n>` for the other.
