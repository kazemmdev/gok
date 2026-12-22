# Working with the AI setup

This service ships with a Claude Code setup: rules, agents and commands that plan work as
GitHub issues and build it test-first, one issue per session. This page is for the people
driving it.

## Before the first session

- Install [Claude Code](https://claude.com/claude-code) and the GitHub CLI (`brew install gh`),
  then `gh auth login --scopes repo`.
- `bash scripts/setup-hooks.sh` once per clone: the pre-commit hook runs `scripts/check.sh`.
- Run `claude` in the service folder, then `/bootstrap`. It runs once and deletes itself:
  1. connects GitHub (offers `gh repo create` when there is no remote, asks before running it);
  2. interviews you about purpose, features, entities, access, invariants, versions and what
     is out of scope;
  3. writes `CLAUDE.md`, `specs/mission.md` and `.claude/archive/`;
  4. drafts the plan with the `planner` agent and shows it to you;
  5. after you approve, creates labels, one milestone per version, phase parent issues and
     their slices as sub-issues;
  6. turns the invariants into `check.sh` greps or review checklist lines.

  Then you review, commit and push.

## The plan lives in GitHub Issues

```
milestone v0.2.0          a version
  └─ P3 · Orders          a phase: parent issue, label `phase`
       ├─ #41 Create an order        a slice: one /task session
       └─ #42 Cancel an order        Blocked by: #41
```

Progress, decisions and what shipped are issue comments. There are no state files. Labels:
`phase`, `ready-for-agent`, `bug`, `follow-up`, `human` (yours: agents skip it), `lesson`,
`area:<name>` (which `.claude/archive/` file applies). Details: `docs/agents/issue-tracker.md`.

## Daily loop

```
claude
/start-session          where things stand and the next unblocked slice
/task 41                one issue: tests first, build, check, review, draft pull request
/clear                  always, after each task
```

`/task` works in `.claude/worktrees/<n>` on its own branch; your checkout stays as it is. It
pushes that branch and opens a draft pull request with the decisions the agents made and the test
for each acceptance line. You review and merge it, and the merge closes the issue. To change
something, comment on the pull request and run `/task 41` again. Close the milestone and tag the
release when its last issue closes.

Two hooks in `.claude/settings.json` keep this honest. `gok ai:guard` stops an agent that pushes
another branch, merges, or skips the commit checks. `gok ai:report` sends a worker back when it
does not say what it decided. The guard catches mistakes; it is no sandbox. For a rule nobody can
pass, protect `main` on GitHub.

## Several tasks at once

Open a terminal per issue, each in the service folder:

```
terminal 1:  claude → /task 10
terminal 2:  claude → /task 12
```

- **Watch.** Open `.claude/worktrees/10` in your editor to see the task's code and its changes
  as the agent writes them.
- **Switch.** Click the other terminal to answer a question. A paused task waits for you; the
  other one keeps running.
- **Edit.** Change any file in a task's folder and save. The agent keeps your edits. To ask for
  something instead, type it in that task's terminal.
- **Confirm.** You approve in the pull request. Nothing reaches `main` until you merge it.

What keeps the tasks apart:

- Each gets its own folder and branch, so they cannot overwrite each other's files.
- Before building, `/task` compares its issue with the ones in flight: their `Touches:` lines
  and the files they changed. On an overlap it stops and names an issue that can run instead.
- When a task finishes, it test-merges the other branches and names any files that conflict.
- Two new modules both add a line to `modules/modules.go`, so the second pull request can
  still conflict there. After the first one merges, run `/sync 12`, which updates the other
  pull request.
- An issue blocked by #10 can start once #10 is merged to `main`.
- After a branch is merged, remove its folder: `git worktree remove .claude/worktrees/10`.

Each worktree starts with a copy of your `.env`. Tests use in-memory SQLite and stay separate.
With a MySQL or Postgres `.env`, the worktrees share that database: set another `DB_DATABASE`
in a worktree's `.env` before running migrations there. To serve two at once, change
`HTTP_PORT` too.

## Commands

| Command          | What it does                                                                 |
| ---------------- | ---------------------------------------------------------------------------- |
| `/bootstrap`     | One-time setup: GitHub, interview, plan as milestones and issues. Deletes itself. |
| `/start-session` | Reads git and the tracker; names the in-progress issue or the next slice     |
| `/plan <idea>`   | Interviews you about a new feature or a change, drafts where it fits (open phase, current milestone, a new version, or changes to open issues), and creates the issues after you approve |
| `/task <n>`      | Runs one issue end to end and opens a draft pull request                     |
| `/sync <n>`      | Merges the latest main into an issue's branch, so its pull request merges cleanly |
| `/check`         | Runs `scripts/check.sh` and reports only failures                            |
| `/end-session`   | Leaves a progress comment on the issue so the next session starts clean      |
| `/retro`         | Weekly: turns `lesson` issues into checks or rules, then closes them         |

## Agents

| Agent      | Job                                                              | Model      |
| ---------- | ---------------------------------------------------------------- | ---------- |
| `planner`  | Fits a feature into the milestones; drafts issues, writes none   | opus       |
| `builder`  | Implements one issue, red → green                                | per `/task`|
| `tester`   | Second pass on required coverage; never edits production code    | sonnet     |
| `reviewer` | Reviews the diff against the issue and the rules; read-only      | opus       |
| `scribe`   | Writes progress comments; opens follow-ups                       | sonnet     |
| `locate`   | "Where is X"                                                     | haiku      |

## A new feature or a change of plan

Run `/plan` with one sentence. It asks exact questions, one decision each, and reads its
understanding back for you to confirm. Then the `planner` agent proposes where the work
goes and which open issues change, and nothing is created until you approve. It plans as few
issues as it can (one for a small feature, a phase with 2–4 slices for a larger one) and keeps
each short enough to read in 30 seconds. A request listed as out of scope in
`specs/mission.md` is refused until you move it there yourself.

## Where knowledge goes

| It is…                                   | It goes in                                   |
| ---------------------------------------- | -------------------------------------------- |
| A rule every change must follow          | `CLAUDE.md` (150-line cap)                   |
| A rule for one area, a review rule       | `.claude/archive/` (5 KB per file)           |
| A decision with alternatives             | `docs/adr/NNNN-*.md`                         |
| Scope and what we refuse                 | `specs/mission.md` (yours)                   |
| Progress, decisions in flight            | the issue's comments                         |
| Anything a grep can catch                | `scripts/check.sh`                           |

Agents write docs with the `writing-for-agents` skill; use it too when you edit them by hand.

## Updating the setup

`gok ai:update` refreshes the files gok owns (agents, commands, skills, the hook, this page,
`docs/agents/issue-tracker.md`) to the version of your `gok` CLI. A file you changed is kept
and listed; `--force` replaces it anyway. Files the service owns (`CLAUDE.md`, the archive,
specs, ADRs, `check.sh`, settings) are never touched. `.claude/gok-ai.json` records what was
installed.
