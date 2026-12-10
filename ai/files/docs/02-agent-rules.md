# Agent rules

The authoritative agent instruction file is **`/CLAUDE.md`** at the repo root,
because Claude Code loads that path automatically.

## Maintaining it

- Keep it **under 150 lines**. It is loaded on every session; every line costs
  tokens on every request. Length is a real cost, not a preference.
- Add a rule only after the agent has made the same mistake twice.
- When a rule stops being violated for months, consider deleting it.
- Rules are imperative and testable. "Prefer clean code" is useless. "No database
  calls outside `services/`" is enforceable.

## Where a lesson belongs

`/retro` moves each lesson to the cheapest layer that can enforce it:

1. A check in `scripts/check.sh`: free, deterministic, permanent.
2. A line in `CLAUDE.md`: costs tokens on every request.
3. A line in one agent's file: costs tokens only when that agent runs.
4. A line in `docs/state/LESSONS.md`: only if none of the above fit.

## Session hygiene — where the token cost actually is

Cost scales with how much context every request carries, so a session that has
been open all day is expensive on *every* turn, including the trivial ones.

1. **`/clear` when the task changes.** The biggest lever, and it is free.
2. **`/compact` mid-task** when a task genuinely is long, rather than letting the
   window fill.
3. **Load docs per the `00-index.md` table, and by section.**

## On subagents

A subagent does the searching in its own window and returns a short answer,
keeping the main session small. Used for search, they *reduce* total cost. They
stop being cheap when spawned to re-derive context the main session already has.
Use the `locate` agent for plain "where is X" lookups.
