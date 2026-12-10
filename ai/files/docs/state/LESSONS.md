# Lessons

Working memory for the agent pipeline. **Hard cap: 30 lines** — enforced by
`scripts/check.sh`, not by good intentions.

A lesson only lives here if it could not be pushed somewhere cheaper. `/retro`
promotes each one to the cheapest layer that can enforce it:

1. a grep in `scripts/check.sh` — free, deterministic, permanent
2. a line in `CLAUDE.md` — costs tokens every request, 150-line hard cap
3. a line in the relevant `.claude/agents/*.md`
4. only if none of the above fit — a line here

Promoted lessons are **deleted** from this file. That deletion is the whole point;
without it this becomes a swamp nobody reads.

---

_(empty — nothing learned yet that a check could not catch)_
