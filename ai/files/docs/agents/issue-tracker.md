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
- **Slice** = a sub-issue of a phase, in the same milestone, with one `area:*` label. Small
  enough to build, review and commit in one session; testable on its own.

### Phase body

```markdown
## Goal
One paragraph: what a caller can do when this phase is done.

## Generators
- gok make:module Order customer_id:foreign total:decimal=12,2 status:string=20
- gok make:action Order Cancel

## Exit criteria
- [ ] Checkable statements: endpoints, statuses, rules, check.sh green.

## Slices
Listed automatically as sub-issues.
```

### Slice body

```markdown
Blocked by: #<n>          (only if it is; omit otherwise)

## What
The behaviour, in the caller's terms.

## Acceptance
- [ ] `POST /orders` with a valid body → 201 and the resource.
- [ ] Missing `customer_id` → 422 with a field error.
- [ ] Each rule the slice adds, as a testable line.

## Notes
Generator command for this slice, files it touches, ADRs it depends on.
```

Order slices so a parent entity is generated before anything with a foreign key to it.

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
  every blocker is closed.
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
- A question only the owner can answer → an issue labelled `human`, linked from the one it blocks.
- Progress and closing comments → `scribe` writes them (`.claude/agents/scribe.md`).
- A new feature, version or change of plan → `/plan`, never an ad hoc issue.
