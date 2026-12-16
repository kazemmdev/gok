# Knowledge index

Read in this order before changing code, and only what the ticket needs.

## Always

1. [`archive/overview.md`](archive/overview.md): what this service is and the boundaries that
   constrain every change.
2. The ticket: `gh issue view <n> --comments`, and its parent `phase` issue if any. Its
   `area:*` label names the one archive file to read next.

Where things stand: the open issues in the current milestone, never a file.

## Specs (source of intent, owned by the owner)

| Document                                     | Read when                                                         |
| -------------------------------------------- | ----------------------------------------------------------------- |
| [`../specs/mission.md`](../specs/mission.md) | The change touches scope, the service boundary, or what we refuse |

## Archive (stable knowledge)

Read `overview.md` always; read an area file when the ticket's `area:*` label names it.

| Document                                     | Label       | Covers                                                       |
| -------------------------------------------- | ----------- | ------------------------------------------------------------ |
| [`archive/overview.md`](archive/overview.md) | all         | Boundary, architecture, planning rule, verification, gotchas |
| [`archive/data.md`](archive/data.md)         | `area:data` | Entities and the rules the schema cannot express             |

Add a row when an area gets its own file (`archive/<area>.md` with label `area:<area>`).

## Agent references

| Document                                                             | Read when                             |
| -------------------------------------------------------------------- | ------------------------------------- |
| [`../docs/agents/issue-tracker.md`](../docs/agents/issue-tracker.md) | Creating, editing or closing an issue |
| [`../docs/agents/testing.md`](../docs/agents/testing.md)             | Writing or reviewing a test           |

## ADRs

One file per decision in [`../docs/adr/`](../docs/adr/) (format: `docs/adr/README.md`). Read
the ADRs a ticket or its archive file names. A change that contradicts an ADR says so in one
line and waits for the owner; a reversal is a new ADR marking the old one superseded.

| ADR | Decision |
| --- | -------- |
