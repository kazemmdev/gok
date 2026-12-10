---
description: Write down where you got to, so the next session can start clean
allowed-tools: Read, Edit, Write, Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(wc:*)
---

Update `docs/state/CURRENT.md` so the next session can start from `/clear`
instead of inheriting this one's context.

1. `git status --short` and `git diff --stat` to see what actually changed.
2. Rewrite these sections of `docs/state/CURRENT.md`:
   - **Updated** date, **Phase**, **Status**
   - **Working on now** — one honest sentence. If something is half-done,
     say what is half-done and where the loose end is.
   - **Next 3 actions** — concrete enough to act on without re-deriving
     anything from this conversation.
   - **Blocked / waiting** — real blockers only.

## The 50-line cap is enforced, not aspirational

3. **Rewrite the section, never append to it.** A finished branch does not stay
   under "Working on now" — it collapses to one clause or disappears. Five
   completed features described in past tense is a changelog, and `git log`
   already is one.
4. Route anything that is not *"where I am and what is next"* out of the file:
   - A non-obvious fact that will cost time when re-derived → the right section
     of `docs/state/GOTCHAS.md`.
   - Why a shape was chosen → an ADR in `docs/07-decision-log.md`.
   - Something provable by a test or explained next to the code → **leave it
     there and write nothing.** That is the cheapest home there is.
   - A question answered this session → out of
     `docs/state/OPEN-QUESTIONS.md`, into an ADR.
5. **Then run `wc -l docs/state/CURRENT.md`.** Over 50, cut until it is under —
   deleting stale lines, not compressing prose into density nobody can read.
   Report the final count.

Do not commit unless I ask.

Then tell me it is safe to `/clear`.
