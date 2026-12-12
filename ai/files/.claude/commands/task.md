---
description: Run one task end to end — scope check, failing tests, build, review, commit
argument-hint: "[1|2|3 or a task description]"
allowed-tools: Read, Edit, Grep, Glob, Agent, Bash(bash scripts/check.sh), Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*), Bash(git checkout:*), Bash(git branch:*)
---

Run **one** task from `docs/state/CURRENT.md` all the way to a commit,
test first: failing tests, then the code that makes them pass.

Argument: `$ARGUMENTS` — which of the "Next 3 actions" to run (default 1),
or a task description to run instead of the list.

One task per session. At the end you will tell me to `/clear`. Do not
start a second task in this session, however small the first one turned
out to be — the point of stopping is that the next task starts on a clean
context, not that you are out of work.

---

## 1. Orient — cheaply

Read `docs/state/CURRENT.md` and `docs/state/LESSONS.md`. That is all.
Do not read the `docs/` tree, `07-decision-log.md` in full, or `ARCHIVE.md`
in full.

## 2. Scope gate

Is this task inside the current phase per `docs/05-roadmap.md`?

If it is not, **stop and say so.** Do not build it, do not build a
"small first piece" of it. This gate is the only thing enforcing the
do-not-build-ahead rule. Say which phase it belongs to and what the
in-phase alternative is.

## 3. Branch

Cut a new branch from the trunk named in `CLAUDE.md`, per its git workflow.

## 4. Load only what the task needs

Use the task → document table in `docs/00-index.md`. Load exactly the
rows that match. If the task is not in the table, it probably needs no
doc beyond `CLAUDE.md`.

## 5. Tests first (red)

Every task that adds or changes behaviour is built test first. A new module
always is.

Dispatch **`tester`** in **red** mode with the task statement, the docs you
loaded and the module it touches. It writes the tests that describe the
behaviour in `modules/<name>/<name>_test.go`: each endpoint's success status
and payload, the validation failures, and every rule the task names (404,
409, permissions). It runs them and reports them failing.

Read the report before going on:

- Each test must fail because the behaviour is missing: a compile error
  naming the package or function still to be written, a 404 for a route that
  does not exist yet, a wrong status or payload. A test that fails for any
  other reason (a typo, a wrong import, a broken helper) goes back to
  `tester`.
- A test that already passes proves nothing about this task. Have `tester`
  sharpen it or drop it.

Skip this step only for tasks with no behaviour to test: docs, config, seed
data. Say that you skipped it and why.

## 6. Build (green)

Dispatch **`builder`** with: the task statement, the docs you loaded,
the specific files it should touch, and **the test files from step 5**.
Its job is to make those tests pass without editing them. Pick its model
with the `model` parameter:

| Task shape | Model |
|---|---|
| Migrations, `WhereRaw`/raw SQL, multi-connection data | `opus` |
| Auth, API keys, permissions middleware | `opus` |
| Money, or anything else that is costly to get wrong | `opus` |
| Actions (business logic), new modules | `sonnet` |
| Handlers, DTOs, routes, validation tags | `sonnet` |
| Docs, seeders, config, `.env.example` | `haiku` |

When a task spans rows, take the highest. Getting a migration wrong costs
a hand-written corrective migration; getting a component wrong costs a
re-render.

For "where does X live" during any of this, use **`locate`**, not a
general search — it runs on haiku for a fraction of the cost.

If `builder` reports that a test is wrong, not the code, send its reason to
`tester` and let `tester` change the test. That counts as a repair round
(step 8). `builder` never edits the tests itself: a test rewritten by the
code it checks stops testing anything.

## 7. Check

Run `bash scripts/check.sh`. `builder` should have run it already; run it
again anyway, because "I ran it" and "it passes now" are different claims.

If it fails, send it back to `builder` — this counts as a repair round.

Then confirm the tests from step 5 are intact: read the test files again
and check that nothing `tester` wrote was deleted, skipped or loosened.

## 8. Review

Dispatch **`reviewer`** on the diff.

If it returns blocking findings, send them to `builder` and re-review.
**At most two repair rounds.** After the second, stop and hand me what is
left with the findings verbatim. Two agents passing a file back and forth
is the single most expensive failure mode of this setup, and the cap is
what prevents it.

## 9. Record

Dispatch **`scribe`** with a factual summary of what happened, including
anything half-finished. It rewrites `CURRENT.md` and appends to
`ARCHIVE.md`.

If something came up that no automated check could have caught, hand that
to `scribe` for `LESSONS.md` too. Be strict: a lesson is something that
would have saved you an hour, not something you happened to notice.

## 10. Commit

`git add` the relevant paths and commit. You do not need to ask.

Then fill the sha into the line `scribe` appended to `ARCHIVE.md` — it
wrote that line before the commit existed, so it could not know it, and an
archive line without a sha is much harder to trace back later.

**Leave that edit uncommitted** so the next task's commit carries it. Do
not amend to include it: amending rewrites the very sha you just recorded,
so the line would be wrong again. A commit cannot contain its own hash —
recording it always lags by one commit.

The `.githooks/pre-commit` hook runs `scripts/check.sh` on the way through,
so a broken commit cannot land even if something above was skipped. Never
pass `--no-verify` — it is in the deny list precisely because bypassing
that hook would make every other gate in this file optional.

**Do not push.** Push is the first irreversible step and stays mine.

If a repair round was capped at step 8 and blocking findings are still
open, do **not** commit. Leave the work in the tree and hand me the
findings — a red review that gets committed anyway is worse than no
review, because the next session will trust the commit.

## 11. Stop

Tell me, in a few lines: what was done, the commit sha, anything left
open, and that it is safe to `/clear`.
