---
description: Promote each lesson to the cheapest layer that can enforce it, then delete it
allowed-tools: Read, Edit, Write, Grep, Glob, Bash(bash scripts/check.sh), Bash(git log:*), Bash(git diff:*), Bash(wc:*)
---

Improve the workflow itself. Run this weekly, or whenever something in the
pipeline annoyed you twice.

Argument: `$ARGUMENTS` — an optional lesson to add before processing.
With no argument, process what is already in `docs/state/LESSONS.md`.

---

## The idea

A lesson written as prose in a file is the weakest possible form of it.
It costs tokens on every session that reads it, and it gets skimmed and
then ignored. A lesson compiled into a grep costs nothing forever and
cannot be ignored.

So: for each entry in `LESSONS.md`, find the **cheapest layer that can
enforce it**, move it there, and delete the prose.

## The ladder — try each rung in order

**1. A check in `scripts/check.sh`.** Best outcome by a wide margin:
free, deterministic, runs on every commit through the pre-commit hook,
and costs zero tokens forever. Ask "could a grep have caught this?" more
aggressively than feels reasonable — most style and layering rules can be,
and the existing checks in that file are the pattern to copy.

Write it in the same shape as the neighbouring checks: `say`, then a
guarded `grep`, then `ok`/`bad`/`skip`. A check that fails when a file
does not exist yet is worse than no check — guard it.

Then run `bash scripts/check.sh` and confirm the new check is green on a
clean tree. If it is red, either the codebase genuinely violates it —
fix that, or record why not — or your check is too broad. A check with
false positives gets disabled within a week.

**2. A line in `CLAUDE.md`.** Only if it is a rule about how code must be
written and no grep can see it. `CLAUDE.md` is loaded on every single
request and capped at 150 lines by `check.sh`, so this is the most
expensive rung with a hard ceiling: **once it is at the cap, to add a line
here, remove one.** Say which line you removed and why it had stopped
earning its place.

**3. A line in the relevant `.claude/agents/*.md`.** For lessons about how
an agent should behave rather than how code should look — `builder`
over-reaching, `reviewer` re-reporting what `check.sh` already caught,
`scribe` dropping a loose end. Costs tokens only when that agent runs,
which is why it beats `CLAUDE.md` whenever it fits.

**4. Leave it in `LESSONS.md`.** Only when none of the above fit. Say
explicitly why not, in the retro report — "no grep can see this and it is
not about a specific agent" is a real answer; "did not try" is not.

## After each promotion

**Delete the lesson from `LESSONS.md`.** This is not optional and it is
the whole mechanism. A `LESSONS.md` that only grows becomes a file nobody
reads, which makes every lesson in it worthless including the good ones.
The 30-line cap in `check.sh` exists to force this, but do not wait to be
forced.

## Also worth doing while you are here

- Look at the last few entries in `docs/state/ARCHIVE.md`. If the same
  gotcha appears twice, that is a lesson that never got written down.
  It goes on the ladder like any other.
- If a check in `check.sh` has never once fired since it was written and
  the thing it guards can no longer happen, delete it. The script is only
  fast because it is small.

## Report

For each lesson: where it went, and what you deleted. Then the new line
count of `LESSONS.md` and `CLAUDE.md` against their caps.

If nothing was promotable, say so in one line. A retro that invents work
to look productive is worse than one that finds nothing.
