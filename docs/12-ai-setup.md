# AI setup (Claude Code)

`gok new --ai` (the default) adds a Claude Code setup. It is adapted from a
project template for planning and building with agents:

| Path                                                              | What it is                                                             |
| ----------------------------------------------------------------- | ---------------------------------------------------------------------- |
| `CLAUDE.md`                                                       | rules for this service: stack, layout, layering, conventions, never-do |
| `.claude/commands/bootstrap.md`                                   | **`/bootstrap`**: interview → scope, data model, roadmap               |
| `.claude/commands/task.md`                                        | `/task`: one roadmap task from scope check to commit                   |
| `.claude/commands/{start,end}-session.md`, `check.md`, `retro.md` | session hygiene                                                        |
| `.claude/agents/`                                                 | `builder`, `tester`, `reviewer`, `scribe`, `locate`                    |
| `.claude/skills/gok/SKILL.md`                                     | the gok cheat sheet the agents load when needed                        |
| `docs/`                                                           | scope, data model, architecture, roadmap, testing, decisions, state    |
| `scripts/check.sh`                                                | build, gofmt + vet, layering greps, size caps, tests                   |

## The flow

1. `claude`, then `/bootstrap`. It asks about the service's purpose, entities and
   fields, relations, databases, endpoints and invariants, a few questions at a time.
2. It writes `docs/01-scope.md`, `docs/03-data-model.md` and `docs/05-roadmap.md`.
   Every phase in the roadmap lists **the exact `gok make:module ...` commands** it
   will run. Then it stops for your approval.
3. You review and commit, then `/clear` and `/task 1`. Each task builds, tests,
   runs `check.sh`, is reviewed and is committed on its own branch.

`scripts/check.sh` runs on every commit (through `.githooks/pre-commit`). Until
`/bootstrap` has run, it fails on purpose, with "unfilled placeholders".
