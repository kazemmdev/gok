# Roadmap

Phase order is dependency-driven, not preference. Do not start a phase before the
previous one's exit criteria are met — the exit criteria exist to stop
half-finished features accumulating.

Tag features with their phase, like `[P2]`. These tags are binding: `/task` refuses
work from a later phase.

---

{{PHASES}}

<!-- Shape of each phase:
## Phase 0 — Foundation
- What gets built, as a short list
**Exit criteria:** what must be true, and checkable, before moving on.
-->
