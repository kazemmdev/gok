---
description: Orient at the start of a session, cheaply
allowed-tools: Read, Bash(git log:*), Bash(git status:*), Bash(git config --get core.hooksPath)
---

Get oriented for this session. Be frugal — the point of this command is
that a fresh session costs less than continuing an old one.

1. Read `docs/state/CURRENT.md`.
2. Read `docs/state/OPEN-QUESTIONS.md` **only** if the work touches a
   phase listed there as blocked.
3. `git log --oneline -5`, `git status --short` and
   `git config --get core.hooksPath`.

Then tell me, in under ten lines: current phase, what's in progress, and
the next action.

**Do not** read the whole `docs/` tree, `docs/07-decision-log.md` in full,
or `docs/state/GOTCHAS.md`. Load a doc only when a task actually needs it,
per the table in `docs/00-index.md`.

Say so in one line before anything else if either of these is true:

- `core.hooksPath` is not `.githooks`: commits are not gated until
  `bash scripts/setup-hooks.sh` runs.
- `CURRENT.md` is over 50 lines: it is the file that makes a fresh session
  cheap, and it only breaks that promise by growing.
