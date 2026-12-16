---
description: One-time setup — connect GitHub, interview the owner about scope and features, write the plan as milestones and issues, fill the blanks, then remove itself
allowed-tools: Read, Edit, Write, Grep, Glob, Agent, AskUserQuestion, Bash(command -v gh), Bash(gh auth status:*), Bash(gh repo view:*), Bash(gh issue:*), Bash(gh api:*), Bash(gh label:*), Bash(git status:*), Bash(git log:*), Bash(git remote:*), Bash(git init:*), Bash(git rev-parse:*), Bash(ls:*), Bash(cat:*), Bash(bash scripts/check.sh), Bash(bash scripts/setup-hooks.sh)
---

This is a gok service: a Go JSON API built from feature modules (see `CLAUDE.md`). Turn the
generic setup into a plan for **this** service, kept on GitHub Issues. Work through the steps
in order. Generate no code in this command.

## 1. Connect GitHub

Done when `gh` can read and write issues on this repo's `origin`. Check each in order and stop
at the first that fails:

1. **`gh` installed**: `command -v gh`. Missing → tell me to install it
   (`brew install gh`, or https://cli.github.com) and stop until I say it is done.
2. **Signed in**: `gh auth status`. Not signed in, or the `repo` scope is missing → ask me to
   run `! gh auth login --scopes repo` (or `! gh auth refresh --scopes repo`) in this prompt,
   then check again.
3. **A git repo**: `git rev-parse --is-inside-work-tree`, else `git init`.
4. **A GitHub remote**: `git remote get-url origin`. None → ask me with `AskUserQuestion`:
   create one (recommended) or use an existing repo. To create: ask owner, name (default: this
   folder's name) and visibility (private recommended), show me the exact command, and run
   `gh repo create <owner>/<name> --private --source . --remote origin` only after I say yes.
   It pushes nothing. Existing: ask for `owner/name`, then `git remote add origin <url>`.
5. **Access**: `gh repo view --json nameWithOwner,viewerPermission,hasIssuesEnabled`.
   `viewerPermission` must be `ADMIN`, `MAINTAIN` or `WRITE`; otherwise tell me which account
   needs access to which repo and stop. Issues disabled → ask me before running
   `gh repo edit --enable-issues`.

## 2. Look before asking

- `git log --oneline -3`, `ls modules/ database/migrations/`, `cat bootstrap/app.go`,
  `config/database.go`, `.env.example`: which modules, migrations and drivers exist.
- Open milestones and issues, if the repo already has any (`docs/agents/issue-tracker.md`).
Treat what exists as evidence. Read nothing else yet.

## 3. Interview

Use `AskUserQuestion` in batches of at most four, your recommendation first. Skip what step 2
answered for certain; confirm what you only inferred. Word every question per
`.claude/commands/plan.md` § Interview, "How to ask". Use plain chat for open questions, one
at a time. Ask follow-ups until each answer is concrete enough to write an acceptance line
from; an answer like "manage orders" is not yet one.

1. **Purpose and boundary**: what this service does, for whom, which services call it and
   which it calls. It is one microservice: name what it owns and what it leaves to others.
2. **Features**: the general features, in the caller's words. For each: what a caller can do
   afterwards, and how we will know it works.
3. **Entities**: the nouns it owns, their fields with types
   (`string text int bigint bool decimal float timestamp date json uuid foreign`), which are
   required, unique, or have defaults; relations and what a delete does to children.
4. **Databases**: one connection, or does an entity live on another (`--db=<name>`)? Which
   driver per connection?
5. **Access**: who may call what: public, an API key between services, or a user token.
6. **Invariants**: propose 5–8 that fit and ask what would be disastrous to get wrong.
   Candidates: every write is validated by an `Input` with `validate` tags · no endpoint
   returns the integer id · money is `decimal`, never `float` · every list is paginated ·
   deletes of X are soft / forbidden while Y exists · times are UTC · calls between services
   need `API_KEY` · a migration is never edited once merged.
7. **Versions**: what the first release (`v0.1.0`) must contain to be useful, and what comes
   in the next two or three versions.
8. **Out of scope**: what this service will explicitly not do.

Write down no answer I did not give. Where I do not know yet, write `TBD`; it goes on a
`human` issue in step 6.

Done when you have read the answers back, one or two short lines per topic, and I confirmed
them.

## 4. Fill the blanks

Fill every `{{PLACEHOLDER}}` (use the `writing-for-agents` skill for each file):

- `CLAUDE.md`: `PROJECT_SUMMARY` (2–3 sentences), `INVARIANTS` (numbered, each imperative and
  testable). Stay under 150 lines.
- `specs/mission.md`: `SCOPE_SUMMARY`, `CALLERS`, `IN_SCOPE`, `OUT_OF_SCOPE`.
- `.claude/archive/overview.md`: `SERVICE_BOUNDARY` (what it owns, who calls it, what it
  calls), `REVIEW_CHECKS` (step 7 fills it; leave the placeholder until then).
- `.claude/archive/data.md`: `DATA_RULES`, one `##` per entity group with the rules the schema
  cannot express.
- `docs/agents/testing.md`: `EXTRA_COVERAGE`, the service's own must-test areas, or delete the
  line if there are none.
- An ADR in `docs/adr/` for each choice with real alternatives (a server driver over SQLite,
  splitting an entity into its own service, the auth scheme), plus its row in
  `.claude/INDEX.md`.

## 5. Draft the plan

Dispatch **`planner`** with every interview answer verbatim, and say the tracker is new (or
list what step 2 found). Ask for one milestone per version from question 7, phases numbered
from `P1`, and slices for at least the first milestone; later milestones may stay at phase
level with a note that `/plan` will slice them.

Trim the draft to `docs/agents/issue-tracker.md` § How many issues and § Writing an issue. Show
it to me with its issue count and ask: approve, change, or reject. Loop until I approve.

## 6. Create the plan on GitHub

With the commands in `docs/agents/issue-tracker.md`, in this order:

1. Labels, each with `--force`: `phase` 5319e7, `ready-for-agent` 0e8a16, `bug` d73a4a,
   `follow-up` fbca04, `human` b60205, `lesson` c5def5, and one `area:<name>` 1d76db per area
   (`area:data` at least).
2. The milestones, in version order.
3. Each phase parent issue, then each slice, linked as a sub-issue of its phase if it has one.
   Real numbers replace the draft's placeholders in `Blocked by:` lines.
4. Every `TBD`, on `human` issues (`issue-tracker.md` § What goes where).

Done when every item of the approved draft has an issue number.

## 7. Wire up the checks

`scripts/check.sh` already builds, vets, checks gofmt, runs the tests and enforces the
layering rule. For each invariant ask: could a grep catch a violation? If so, add a `forbid`
check and prove it can fail (add a temporary violation, see it go red, remove it). The rest
become lines of `REVIEW_CHECKS` in `.claude/archive/overview.md`.

Then `bash scripts/setup-hooks.sh`.

## 8. Remove the setup

1. Delete the `# bootstrap:begin` to `# bootstrap:end` block from `scripts/check.sh` once no
   placeholder remains.
2. Delete this file, `.claude/commands/bootstrap.md`.
3. Run `bash scripts/check.sh`. It must pass.

## 9. Report

Do not commit and do not push: the first commit is mine. Tell me, briefly: the repo, the
milestones with their issue counts, the invariants and which have a check, every assumption,
each `human` issue, and the check result. Then: review, commit, push, `/clear`, and
`/task <first slice>`.
