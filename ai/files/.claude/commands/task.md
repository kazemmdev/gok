---
description: Run one GitHub issue end to end — scope, branch, build test-first, check, review, record, commit
argument-hint: "<issue number>"
allowed-tools: Read, Edit, Grep, Glob, Agent, Bash(bash scripts/check.sh), Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*), Bash(git checkout:*), Bash(git branch:*), Bash(gh issue view:*), Bash(gh issue list:*), Bash(gh api:*), Bash(go test:*), Bash(go build:*), Bash(go vet:*)
---

Run issue `#$ARGUMENTS` all the way to a commit. With no argument, use the next action
`/start-session` would name, and say which issue you picked.

One task per session. At the end you tell me to `/clear`, however small the task turned out.

## 1. Read the ticket

`gh issue view <n> --comments`, and its parent `phase` issue if it has one. State the
title and milestone.
Then read `.claude/INDEX.md`, `.claude/archive/overview.md`, the archive file named by the
`area:*` label, and only the ADRs that file or the ticket names. Nothing else yet.

## 2. Scope gate

Is the issue unblocked (every `Blocked by:` issue closed), in the current milestone, not
labelled `human`, and the work I asked for rather than a neighbour of it? If not, **stop and
say so**: what blocks it, and the unblocked alternative. Do not build a "small first piece"
of a blocked or later-milestone issue.

A product decision the issue leaves open: ask per `CLAUDE.md` § When to stop and ask, then
continue. A change of scope is `/plan`'s job, not this command's.

## 3. Branch

Name it per `CLAUDE.md` § Git. Stay on the branch if it already exists.

## 4. Verify the model

Done when every archive claim the code you will touch depends on has been checked against the
code. A stale claim gets fixed or recorded on the ticket before dependent code is written.

## 5. Build, test-first

Dispatch **`builder`** with the issue text, the docs you loaded, the files to touch, the
generator command the phase or the issue lists, and the seams you expect it to
test at. Pick its model:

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
§ Required coverage. Otherwise skip it and say why.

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

## 10. Commit

`git add` the relevant paths and commit with a conventional prefix and `(#<n>)` in the
subject. The pre-commit hook runs `check.sh`; never pass `--no-verify`.

**Do not push.** Push stays mine.

## 11. Record

Dispatch **`scribe`** with a factual summary: the issue number, the commit sha, the
verification commands and their results, anything half-finished, decisions I made,
follow-ups and lessons (a lesson is something that would have saved an hour, nothing
smaller). It closes or comments on the issue, and closes the phase when its last slice closes.

## 12. Stop

Tell me in a few lines: what was done, the sha, what is left open, and that it is safe to
`/clear`.
