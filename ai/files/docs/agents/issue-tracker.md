# Issue tracker: GitHub

All work lives in GitHub issues on this repo's `origin`, driven with the `gh` CLI. There are no
state files: where things stand is the open issues and their last comments. In `gh api` paths,
`{owner}/{repo}` is filled in by `gh` from the current repo; type it literally.

## The shape of the plan

```
milestone v0.2.0        a version: one releasable increment, its theme in the description
  └─ P3 · Orders        a phase: parent issue, label `phase`, same milestone
       ├─ #41 Create an order        a slice: sub-issue, one /task session
       └─ #42 Cancel an order        Blocked by: #41
```

- **Milestone** = a version, titled `vMAJOR.MINOR.PATCH`. Its description is one line of theme
  plus the exit criteria. Versions ship in order; the current milestone is the lowest open one.
- **Phase** = a parent issue titled `P<n> · <Title>`, numbered across the whole project, never
  reused. It belongs to exactly one milestone. A phase too big for its version splits first.
- **Slice** = one behaviour a caller can use, built, reviewed and committed in one session.
  A sub-issue of its phase if it has one, in the same milestone, with one `area:*` label.

### How many issues

Use the fewest issues that each still fit one session.

- A feature that fits one session is **one issue**: a slice in an open phase, or on its own in
  the milestone with no phase.
- A larger feature is one phase with 2–4 slices. At five or more, merge slices first; keep the
  fifth only with a reason in the draft.
- One module's CRUD is one slice. Its migration, validation, tests and docs belong to it.
- Split only where the work outgrows a session or one part must ship before another.

### Writing an issue

The owner should understand an issue in 30 seconds. Body: at most 15 lines for a slice, 20 for
a phase.

- **Title**: a verb and its object, up to 8 words: "Cancel an order".
- **Plain, short sentences.** One fact per line, stated once. Name the exact endpoint, field
  and status code.
- **Acceptance**: 3–6 lines, each one check. Cases with the same result share a line;
  every rule the owner gave stays.
- Leave out background, implementation steps, what `CLAUDE.md` already requires, and any
  section with nothing to say.

### Phase body

```markdown
## Goal
One or two sentences: what a caller can do when this phase is done.

## Generators
- gok make:module Order customer_id:foreign total:decimal=12,2 status:string=20
- gok make:action Order Cancel

## Exit criteria
- [ ] Up to 4 checkable results of the phase as a whole.
```

### Slice body

```markdown
Blocked by: #<n>          (only if it is; omit otherwise)
Touches: modules/order    (folders or files it changes, comma-separated)

## What
One or two sentences: the behaviour, in the caller's terms.

## Acceptance
- [ ] `POST /orders` with a valid body → 201 and the resource.
- [ ] Missing `customer_id` → 422 with a field error.
- [ ] Unknown customer → 404.

## Notes
(only if needed) The generator command when no phase lists it, an ADR it depends on.
```

Order slices so a parent entity is generated before anything with a foreign key to it.

## Running in parallel

Each `/task` runs in its own worktree, so several can run at once in separate terminals. Two
issues may run together when they do not **overlap**.

- They overlap when both change the same path: the same module, the same file in `shared/` or
  `config/`, or the same table. One also overlaps another when it needs code the other adds.
- **In flight**: an issue whose branch is not on `main` yet.
  After `git fetch --prune origin`, list them with `git worktree list` and
  `git branch -a --no-merged origin/main --list '*/[0-9]*'`. A squash-merged branch still shows
  there; § Commands, "Blocking" tells whether its commit is on `main`.
- What an issue changes is its `Touches:` line plus the files of its branch:
  `git diff --name-only origin/main...<branch>` and `git -C <worktree> status --short`. With no `Touches:` line, work it out from the issue and the code.
- Files both sides only **add to** are not an overlap: the `All` lists (`modules/modules.go`,
  `database/migrations/migrations.go`, `database/seeders/seeders.go`, `commands/commands.go`),
  `go.mod`, `go.sum`, `.env.example`. Git may still report a conflict there when the second
  branch merges; `/sync <n>` resolves it by keeping both sides.
- **Test-merge**: `git merge-tree --write-tree --name-only --no-messages HEAD <branch>` changes
  nothing; exit code 1 means a conflict, and it names the files (git 2.38+).

## Pull requests

One issue, one branch, one pull request. It opens as a draft once the checks and the review pass.
The owner reads it, merges it, and the merge closes the issue. Title: the commit subject. Body:

```markdown
Closes #<n>

One or two sentences: what a caller can do now.

## Decisions
- **<choice>**: <why>. Not chosen: <alternatives>. (<worker>, or "owner" when I answered)

## Evidence
- [x] <acceptance line> → `<test name>`

## Open notes
- <what the reviewer or a worker left alone>
```

- Copy decisions and evidence from the workers' `report` blocks; add none and drop none. No
  decisions → "The issue settled everything."
- An acceptance line without a test stays unticked, with the reason.
- Leave out an empty § Open notes.
- Last open slice of a phase, and its exit criteria hold → add `Closes #<phase>`.

## Commands

- **Create**: `gh issue create --title "..." --label "..." --milestone "v0.2.0" --body-file -`
  with a heredoc for the body.
- **Read**: `gh issue view <n> --comments`.
- **List**: `gh issue list --state open --milestone "v0.2.0" --label <label>`; add
  `--json number,title,labels` when parsing.
- **Comment**: `gh issue comment <n> --body-file -`.
- **Edit**: `gh issue edit <n> --add-label "..." --remove-label "..." --milestone "..."
  --title "..." --body-file -`.
- **Close**: `gh issue close <n> --comment "..."`; `--reason "not planned"` for dropped work.
- **Milestones**: list with
  `gh api 'repos/{owner}/{repo}/milestones?state=open' --jq '.[] | "\(.number) \(.title) \(.open_issues)"'`.
  Create with `gh api repos/{owner}/{repo}/milestones -f title=v0.2.0 -f description="..."`.
  Rename or redescribe with `gh api -X PATCH repos/{owner}/{repo}/milestones/<number> -f ...`.
- **Sub-issue**: get the child's database id (not its `#number`) with
  `gh api repos/{owner}/{repo}/issues/<child> --jq .id`, then
  `gh api -X POST repos/{owner}/{repo}/issues/<parent>/sub_issues -F sub_issue_id=<id>`.
  List with `gh api repos/{owner}/{repo}/issues/<parent>/sub_issues --jq '.[] | "\(.number) \(.state) \(.title)"'`.
- **Blocking**: `Blocked by: #<n>` as the first line of the body. An issue is unblocked when
  every blocker is closed **and** its code is on the main branch, because new branches start
  there: `git log --oneline --grep '(#<n>)' origin/main` (`main` if the local one is ahead)
  finds its commit. Closed but not there → its pull request has to merge first.
- **Labels**: `gh label create <name> --color <hex> --description "..." --force`.

## Labels

| Label             | Means                                                            |
| ----------------- | ---------------------------------------------------------------- |
| `phase`           | A parent issue `P<n> · …`; its slices are sub-issues             |
| `ready-for-agent` | Scoped enough for `/task` without a question                     |
| `bug`             | Broken behaviour; branch `fix/<n>-…`                             |
| `follow-up`       | Found during other work, deliberately left for later             |
| `human`           | Only the owner can do or decide it; agents do not pick it up     |
| `lesson`          | Would have saved an hour; `/retro` promotes it, then closes it   |
| `area:<name>`     | Names the `.claude/archive/<name>.md` file to read               |

## What goes where

- A decision made during the work → a comment: `Decision (owner, YYYY-MM-DD): …`.
- Questions only the owner can answer → one `human` issue per phase (or per slice without a
  phase), one line per question with a recommended answer, linked from the slices it blocks.
- What a worker decided → the pull request (§ Pull requests).
- Progress comments → `scribe` writes them (`.claude/agents/scribe.md`).
- A new feature, version or change of plan → `/plan`, never an ad hoc issue.
