# Changelog

## Unreleased

- Run several `/task` sessions at once: each issue gets its own worktree, and `/task` stops when its issue overlaps one in flight. Issues have a `Touches:` line, `/task` test-merges the other branches when it finishes, and `/sync <n>` updates a branch after another one merged.
- `/task` asks for your approval before it commits, and keeps edits you make while it works.
- `/task` starts a blocked issue only once its blocker is merged to `main`, not only closed.
- Existing services get this with `gok ai:update`, plus a `.claude/worktrees/` line in `.gitignore` and two manual edits to `scripts/check.sh`, which the service owns. Without the edits, checks in the main checkout also scan the worktrees: in `LINT_CMD`, pipe `gofmt -l .` through `grep -v "^\.claude/"`; in `forbid`, add `--exclude-dir=.claude` to the `grep`.
- `/plan` and `/bootstrap` ask exact questions, one decision each, and read the answers back for confirmation before drafting.
- The AI setup plans fewer, shorter issues: one for a small feature, a phase with 2–4 slices for a larger one, with length limits in `docs/agents/issue-tracker.md`. Existing services get this with `gok ai:update`.
- Fix: `scripts/check.sh` rejected every import of another module, also to call its exported actions, which `CLAUDE.md` allows. It now fails only on another module's model or `Handler`, with the file and line (#5). Services own `check.sh`, so copy the "layering: modules use each other" block from `ai/files/scripts/check.sh`.

## v0.1.3 (2026-12-12)

- The Claude Code setup for services plans in GitHub Issues: versions are milestones, phases are parent issues, slices are sub-issues. The `docs/state/` files and numbered planning docs are gone; knowledge lives in `.claude/archive/`, `specs/mission.md` and `docs/adr/`.
- `/bootstrap` checks `gh` and access (offers `gh repo create`), interviews the owner, creates the plan on GitHub, then removes itself.
- Add `/plan` and the `planner` agent for new features, new versions and changes to the plan.
- `builder` builds test first, red → green; `tester` is a second pass on required coverage.
- Add the `writing-for-agents` skill to services: agents use it to write every doc.
- Add `gok ai:update`: refresh gok's agents, commands and skills in an existing service, keeping files the service changed.

## v0.1.2 (2026-12-10)

- Add the gok logo, in the docs and in the terminal (`gok help`, `gok list`, `gok serve`).
- `gok version` also shows the Go version and platform. A service binary answers `--version`.
- The version comes from the GitHub release gok was installed from. `gok.Version` is now a variable that includes the `v`.
- Fix: new services require the gok release that created them. The v0.1.1 CLI still pinned v0.1.0.
- Add CI.

## v0.1.1 (2026-12-10)

- Add the `auth` package (JWT, password hashing) and the default user module (`gok make:auth`).
- Fix: `web.APIKeyFromEnv` reads the key from `.env`.
- Fix: ship the Claude Code agents and commands with gok.

## v0.1.0 (2026-12-10)

- First release.
