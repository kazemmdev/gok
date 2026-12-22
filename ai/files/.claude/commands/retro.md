---
description: Promote each open lesson issue to the cheapest layer that can enforce it, then close it
allowed-tools: Read, Edit, Write, Grep, Glob, Bash(bash scripts/check.sh), Bash(git log:*), Bash(git diff:*), Bash(wc:*), Bash(gh issue list:*), Bash(gh issue view:*), Bash(gh issue create:*), Bash(gh issue close:*)
---

Improve the workflow itself. Run weekly, or whenever something in the pipeline annoyed you
twice.

Argument: `$ARGUMENTS`, an optional new lesson. Open it as a `lesson` issue first, then
process all of them: `gh issue list --label lesson --state open`.

## Why

A lesson written as prose is the weakest form of it: it costs tokens every time it is read,
and it gets skimmed. A lesson compiled into a grep costs nothing and cannot be ignored. For
each lesson, find the **cheapest layer that can enforce it**, move it there, and close the
issue.

## The ladder, in order

1. **A check in `scripts/check.sh`.** Free, deterministic, runs on every commit. Ask "could a
   grep have caught this?" more aggressively than feels reasonable. Copy the `forbid` shape.
   Run `check.sh` and confirm it is green on a clean tree; then add a temporary violation and
   confirm it goes red. A check that cannot fail protects nothing; one with false positives
   gets disabled.
2. **A line in `CLAUDE.md`.** Only for a rule about how code must be written that no grep can
   see. Loaded on every request and capped at 150 lines: at the cap, adding a line means
   removing one. Say which and why.
3. **A line in `.claude/archive/`.** A review rule goes in `overview.md` § Review checklist,
   which `reviewer` applies to every hunk; a rule about one area goes in that area's file.
4. **A line in one `.claude/agents/*.md` or `.claude/commands/*.md`.** Only for how an agent
   or command behaves that none of the above fit. These files come from gok, and
   `gok ai:update` skips a file you changed, so say in the report that it now differs.

Close each issue with a comment naming where it went (file and line, or the check's name).
If none of the rungs fit, leave it open and say why in the report.

## Also

- Read the comments of the last ten closed issues: list them with
  `gh issue list --state closed --limit 10 --json number,title`, then
  `gh issue view <n> --comments` for each. The same gotcha twice is a lesson nobody wrote;
  open it and run it up the ladder.
- A check in `check.sh` that guards something that can no longer happen gets deleted.

## Report

For each lesson: where it went. Then `wc -l CLAUDE.md` against its 150 cap. If nothing was
promotable, say so in one line; a retro that invents work is worse than one that finds none.
