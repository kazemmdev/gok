# Documentation index

**Purpose:** know which document to read, and which to load into an AI session,
without loading all of them.

---

## Reading order (first time)

1. `01-scope.md` — what is being built and, more importantly, what is not
2. `07-decision-log.md` — why the shape is what it is
3. `03-data-model.md` — the domain
4. `04-architecture.md` — how code is organised
5. `05-roadmap.md` — build order

---

## Start here every session

`docs/state/CURRENT.md` — phase, work in progress, next actions.

Read it instead of continuing yesterday's session. A fresh window that reads
`CURRENT.md` is far cheaper than one carrying eight hours of history, and
`/start-session` does exactly this.

`docs/state/OPEN-QUESTIONS.md` — unanswered questions, only when the work touches
a phase they block.

`docs/state/GOTCHAS.md` — **never read at session start.** Non-obvious facts that
cost time when re-derived. Read the one section your task touches.

---

## Which docs to load per session

`CLAUDE.md` loads automatically. Add **only** what the task needs. Loading
everything wastes context and makes the model less accurate, not more.

| Task | Load in addition to CLAUDE.md |
|---|---|
| Any schema change or new module | `03`, the one domain block; the `gok` skill |
| A new action or endpoint | `03` (the entity's block); the `gok` skill |
| Architecture, a new connection, a call to another service | `04` |
| Writing tests | `06` |
| Planning the next phase | `05`, `01` |

**Rule of thumb:** if a doc isn't in the table for your task, don't load it. Read
the relevant *section*, not the whole file, when a file is large.

### Never load into an agent session

| Path | Why |
|---|---|
| `docs/07-decision-log.md` (whole) | Append-only, so it only grows. Read one named ADR. |
| `docs/state/ARCHIVE.md` (whole) | Append-only. `grep` it for one topic. |
| `go.sum`, `storage/` | Generated or data, never useful context. |

---

## File reference

| File | Contents | Changes? |
|---|---|---|
| `01-scope.md` | Scope, exclusions, definition of done | Rarely |
| `02-agent-rules.md` | How to maintain `CLAUDE.md`, session hygiene | Rarely |
| `03-data-model.md` | Domain entities and their rules | With migrations |
| `04-architecture.md` | Layers, folders, how a request flows | Rarely |
| `05-roadmap.md` | Phases and exit criteria | Weekly |
| `06-testing.md` | What to test and how | Ongoing |
| `07-decision-log.md` | Decisions and their reasoning | Append only |

Add topic docs from `10-` onwards (auth, deployment, and so on), with a row above
and a row in the task table.

---

## Conventions in these docs

- `[P2]` etc. = the phase in which something is built. Do not build ahead.
- ✅ decided · ⚠️ decided with a known tradeoff · ❓ open question
