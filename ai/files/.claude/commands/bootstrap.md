---
description: Interview the owner about this service, write the plan (scope, data model, roadmap with gok commands), fill the blanks, then remove the setup files
---

This is a gok service: a Go JSON API built from feature modules (see `CLAUDE.md`).
Turn the generic setup into a plan for **this** service. Work through the steps
in order and do not generate code until the plan is approved.

## 1. Look before asking

- `git status`, `git log --oneline -3`: is there history already?
- `ls modules/ database/migrations/` and `cat bootstrap/app.go`: which modules,
  migrations and drivers exist? Treat existing code as evidence for answers.
- `config/database.go` and `.env.example`: which connections and drivers are configured.
- Read nothing else yet.

## 2. Interview

Use `AskUserQuestion` in small batches (at most 4 questions each). Skip what
step 1 already answered for certain; confirm what you only inferred. Always put
your recommendation first. Use plain chat for open questions, one at a time.

1. **Purpose:** what does this service do, for whom, and which other services
   call it or does it call? (It is one microservice: name its boundary.)
2. **Entities:** the nouns it owns. For each: its fields with types
   (`string text int bigint bool decimal float timestamp date json uuid foreign`),
   which are required, unique, or have defaults.
3. **Relations:** which entity belongs to which (`<parent>_id:foreign`), and what
   happens to children when a parent is deleted (cascade or set null).
4. **Databases:** one connection, or does some entity live on another
   (`--db=<name>`)? Which driver per connection (sqlite, mysql, mariadb, pgsql)?
5. **Endpoints:** beyond CRUD, which actions (publish, approve, cancel...)?
   Who may call what: public, API key between services, or a user token?
6. **Invariants:** propose 5–8 from the list below that fit, and ask what would be
   disastrous to get wrong here.
7. **Phases:** the first 3–5 phases, and what is explicitly out of scope.

Candidate invariants: every write is validated by an `Input` with `validate` tags ·
no endpoint returns the integer id · money is `decimal`, never `float` · every list
is paginated · deletes of X are soft / forbidden while Y exists · times are UTC ·
calls between services need `API_KEY` · a migration is never edited once merged.

Do not invent an answer. Where the owner does not know yet, write `TBD` and add a
row to `docs/state/OPEN-QUESTIONS.md`.

## 3. Write the plan

Fill every `{{PLACEHOLDER}}` in `CLAUDE.md` and `docs/`:

- `CLAUDE.md`: `PROJECT_SUMMARY` (2–3 sentences), `INVARIANTS` (numbered, each
  imperative and testable). Stay under 150 lines.
- `docs/01-scope.md`: what it is, users, in scope, out of scope, definition of done.
- `docs/03-data-model.md`: one § per entity group with the rules the schema cannot
  express (who may change what, state transitions, uniqueness across fields).
- `docs/05-roadmap.md`: phases `[P0]`, `[P1]`... Each phase lists **the exact
  generator commands** it will run, then the hand-written work, then exit criteria:

  ```
  ## P1 — Catalogue
  - gok make:module Category name:string:unique
  - gok make:module Product category_id:foreign name:string price:decimal=10,2 stock:int:default=0
  - gok make:action Product Publish   — only when stock > 0 (422 otherwise)
  **Exit criteria:** CRUD + publish covered by tests; check.sh green.
  ```

  Order modules so a parent is generated before anything with a foreign key to it.
- `docs/state/CURRENT.md`: phase P0, next 3 actions = the first three commands or tasks.

Then **stop and show the owner the roadmap.** Ask: approve, change, or reject.
Write an ADR in `docs/07-decision-log.md` for any choice with real alternatives
(e.g. Postgres over SQLite, splitting an entity into its own service).

## 4. Wire up the checks

`scripts/check.sh` already builds, vets, checks gofmt, runs the tests and enforces
the layering rule. For each chosen invariant ask: could a grep catch a violation?
If so, add a check in the same shape as the existing ones and prove it can fail
(add a temporary violation, see it go red, remove it). The rest go to the
reviewer's list in `.claude/agents/reviewer.md`.

If the repo has no git yet, run `git init`. Then `bash scripts/setup-hooks.sh`.

## 5. Remove the setup files

1. Delete the `# bootstrap:begin` to `# bootstrap:end` block from `scripts/check.sh`
   once no placeholder remains.
2. Delete this command file.
3. Run `bash scripts/check.sh`. It must pass.

## 6. Report

Do not commit, and do not run the roadmap's generators yet: the first commit and
the start of P0 are the owner's. Tell the owner, briefly: the invariants recorded
and which have a check, every assumption, each `TBD`, and the check result. Then:
review, commit, `/clear`, and `/task 1`.
