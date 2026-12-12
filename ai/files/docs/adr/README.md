# Decisions

One file per decision: `NNNN-short-title.md`, numbered in order. An ADR records **why**; the
code already says what. Never rewrite an accepted ADR: supersede it with a new one that links
back, and mark the old one `Superseded by NNNN`. Add a row to `.claude/INDEX.md` § ADRs.

Write one for a choice with real alternatives: a driver, splitting an entity into another
service, an auth scheme, an API shape other services depend on. Ask the owner first.

```markdown
# NNNN. Short title

Status: Accepted · Date: YYYY-MM-DD

## Context
What forced a decision.

## Decision
What was decided.

## Consequences
What gets easier, what gets harder, what would make us revisit it.

## Rejected
Each alternative, and why not.
```
