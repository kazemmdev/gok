# AI setup (Claude Code)

`gok new --ai` (the default) adds a Claude Code setup to the service. Agents plan the work as
GitHub issues and build it test-first, one issue per session. The service gets its own copy
of this guide in `docs/ai.md`.

## What it adds

| Path                                   | What it is                                                         | Owner   |
| -------------------------------------- | ------------------------------------------------------------------ | ------- |
| `CLAUDE.md`                            | rules: stack, invariants, layout, layering, workflow, never-do     | service |
| `.claude/INDEX.md`, `.claude/archive/` | knowledge map and stable rules per area (`area:*` labels)          | service |
| `specs/mission.md`                     | scope and what the service refuses to build                        | service |
| `docs/adr/`                            | one file per decision                                              | service |
| `docs/agents/testing.md`               | required coverage and how a good test looks                        | service |
| `scripts/check.sh`, `.claude/settings.json` | the commit gate (build, gofmt + vet, layering greps, caps, tests) and permissions | service |
| `.claude/commands/`                    | `/bootstrap`, `/start-session`, `/plan`, `/task`, `/sync`, `/check`, `/end-session`, `/retro` | gok |
| `.claude/agents/`                      | `planner`, `builder`, `tester`, `reviewer`, `scribe`, `locate`     | gok     |
| `.claude/skills/`                      | `gok` (the cheat sheet) and `writing-for-agents` (how to write any doc) | gok |
| `docs/agents/issue-tracker.md`         | the shape of the plan, the `gh` commands, the labels               | gok     |
| `docs/ai.md`, `.githooks/`, `scripts/setup-hooks.sh` | the human guide and the pre-commit hook              | gok     |

Files marked **gok** are refreshed by `gok ai:update`; files marked **service** belong to the
service once written.

## The plan lives in GitHub Issues

There are no state or roadmap files. The plan and its progress are issues:

```
milestone v0.2.0          a version: one releasable increment
  └─ P3 · Orders          a phase: parent issue, label `phase`, lists its gok generators
       ├─ #41 Create an order        a slice: sub-issue, one /task session
       └─ #42 Cancel an order        Blocked by: #41
```

Progress, decisions and what shipped are issue comments, written by the `scribe` agent.
Labels: `phase`, `ready-for-agent`, `bug`, `follow-up`, `human` (only the owner picks it up),
`lesson`, `area:<name>`. Every agent goes through the [GitHub CLI](https://cli.github.com).

## First run: `/bootstrap`

Run `claude` in the service, then `/bootstrap`. It runs once:

1. **Connects GitHub.** It checks that `gh` is installed and signed in with the `repo` scope,
   and stops to ask you when it is not (`! gh auth login --scopes repo`). With no `origin` it
   offers `gh repo create` and runs it only after you say yes. It confirms you can write to
   the repo and that issues are on.
2. **Interviews you** about the purpose and boundary of the service, its features, entities and
   fields, databases, who may call what, invariants, the first versions, and what is out of
   scope. It keeps asking until each answer is concrete enough to test, then reads the answers
   back for you to confirm.
3. **Fills the blanks** in `CLAUDE.md`, `specs/mission.md`, `.claude/archive/` and
   `docs/agents/testing.md`, and writes an ADR for each choice with real alternatives.
4. **Drafts the plan** with the `planner` agent: one milestone per version, phases with their
   exact `gok make:module ...` commands, slices with testable acceptance lines. You approve,
   change or reject it.
5. **Creates it on GitHub**: labels, milestones, phase issues, slices linked as sub-issues.
6. **Wires the checks**: each invariant a grep can catch becomes a `check.sh` check; the rest
   become review checklist lines in `.claude/archive/overview.md`.
7. **Removes itself**: the placeholder check in `check.sh` and `/bootstrap` are deleted, and
   `check.sh` must pass. You commit and push.

Until `/bootstrap` has run, `check.sh` fails on purpose with "unfilled placeholders".

## Daily workflow

```
/start-session     where things stand and the next unblocked slice
/task 41           one issue end to end
/clear             after every task
```

`/task` reads the issue and only the docs it needs, checks the issue is unblocked and in the
current milestone, makes a worktree in `.claude/worktrees/41` on branch `feat/41-…`, then:

- `builder` builds it red → green at named seams. For a new module it writes
  `modules/<name>/<name>_test.go` first, then `gok make:model <Name> <fields...> -m -c`
  generates everything else around the test;
- `tester` adds a second pass when the diff touches required coverage;
- `check.sh` runs, `reviewer` checks the diff against the issue and the rules (at most two
  repair rounds);
- `/task` commits with `(#41)` in the subject, pushes that branch and opens a **draft pull
  request**: the decisions the agents made and what they did not choose, and the test for each
  acceptance line;
- `scribe` comments on the issue with the pull request and opens follow-ups.

You review and merge, and the merge closes the issue. To change something, comment on the pull
request and run `/task 41` again.

Two hooks in `.claude/settings.json` run on your machine:

- `gok ai:guard` checks every shell command of an agent. It blocks a push to anything but the
  issue's own branch, a force-push, a merge (also through `gh api`), and `--no-verify`. If it
  cannot run, the command is blocked. It catches mistakes and is no sandbox: protect `main` on
  GitHub for a rule nobody can pass.
- `gok ai:report` sends `builder` and `tester` back once when their report misses the decisions or
  the evidence.

## Several tasks at once

Run `/task 10` in one terminal and `/task 12` in another. Each works in its own worktree
(`.claude/worktrees/10`) and branch. Switch terminals to answer a paused task, edit its files
yourself if you want, and approve each one in its pull request.

Three things keep them from conflicting on GitHub:

1. **Planning.** Every slice has a `Touches:` line with the paths it changes. `planner` puts
   `Blocked by:` between slices that overlap and says which can run at the same time.
2. **Before building.** `/task` compares its issue with every unmerged issue branch, local or
   on `origin`, and stops on an overlap.
3. **Before merging.** A finished task test-merges the other branches and lists conflicts.
   Two new modules both add a line to `modules/modules.go`, so one can remain there: merge one
   pull request, then run `/sync 12` for the other.

A blocked issue starts once its blocker is merged to `main`, because new
branches start from `main`. After a merge, remove the folder with
`git worktree remove .claude/worktrees/10`. Worktrees copy your `.env`, so with MySQL or Postgres they share one database unless
you change `DB_DATABASE`.

## New features and changes: `/plan`

`/plan add refunds to orders` asks exact questions about the feature, one decision each, and
reads its understanding back for you to confirm. Then the `planner` agent
reads the open milestones and phases and proposes where it goes: new slices in an open phase,
a new phase in the current milestone, a new version, or changes to open issues (new
acceptance lines, a move to another milestone, closing what it replaces). A request listed as
out of scope in `specs/mission.md` is refused until you change the mission. Nothing is
created until you approve.

Plans stay small. A feature that fits one session is one issue; a larger one is a phase with
2–4 slices, where a module's migration, validation and tests are part of its slice. Each issue
reads in 30 seconds: a short title, one or two sentences, 3–6 acceptance lines. The limits are
in `docs/agents/issue-tracker.md`.

## Commands

| Command          | What it does                                                          |
| ---------------- | --------------------------------------------------------------------- |
| `/bootstrap`     | One-time: GitHub, interview, plan as milestones and issues; deletes itself |
| `/start-session` | Reads git and the tracker; names the in-progress issue or next slice  |
| `/plan <idea>`   | Interview, draft with `planner`, create the issues after approval     |
| `/task <n>`      | One issue end to end, up to a draft pull request                      |
| `/sync <n>`      | Merges the latest main into an issue's branch and pushes it           |
| `/check`         | Runs `scripts/check.sh`, reports only failures                        |
| `/end-session`   | A progress comment on the issue, so the next session starts clean     |
| `/retro`         | Turns `lesson` issues into checks or rules, then closes them          |

## Writing docs

Agents use the `writing-for-agents` skill whenever they create or edit a doc: `CLAUDE.md`, an
archive file, an ADR, a skill, an agent, an issue body. It comes from
[mattpocock/skills](https://github.com/mattpocock/skills) (MIT, license next to it).

## Updating: `gok ai:update`

Run it inside a service after installing a newer `gok`. It compares each gok-owned file with
the hash recorded in `.claude/gok-ai.json` when it was written:

- unchanged since gok wrote it → replaced with the new version;
- changed by the service → **kept** and listed; `--force` replaces it;
- deleted by the service → left deleted; `--force` brings it back;
- no longer shipped by gok and unchanged → removed.

`/bootstrap` is never brought back, and the files the service owns are never read or written.
To keep a local change to an agent without losing future updates, put the rule in
`.claude/archive/` instead: `reviewer` applies `overview.md` § Review checklist, and `/retro`
promotes lessons there.
