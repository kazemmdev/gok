---
description: Plan a new feature, a new version, or a change to the current plan, then put it on the issue tracker
argument-hint: "<the feature or change, in a sentence>"
allowed-tools: Read, Grep, Glob, Agent, AskUserQuestion, Bash(gh issue:*), Bash(gh api:*), Bash(gh label:*), Bash(git status:*), Bash(git log:*), Bash(ls:*)
---

Plan `$ARGUMENTS` with me and put it on the issue tracker. Nothing gets built in this command.
With no argument, ask me what I want to add or change.

## 1. Interview

Look first: `specs/mission.md` and the open milestones (`docs/agents/issue-tracker.md`
§ Commands), and the module the request touches, if it exists. Then ask with
`AskUserQuestion`, at most four questions per batch, your recommendation first.

**How to ask.** Every question:

- settles one decision, and its answer would change an issue; skip what the request or the
  code already answers, and confirm what you only inferred;
- is exact: it names the entity, field, endpoint or caller. "Can a customer cancel an order
  after it is paid?", where "How should cancelling work?" would be too open;
- offers options that are concrete outcomes, each saying what happens: "Refuse with 409",
  "Cancel and refund";
- uses short, plain words.

A vague answer ("the usual", "handle errors") gets one follow-up with a concrete example.

**What to cover**, only where it applies:

- **Who and why**: which caller needs this, and what can it do afterwards that it cannot now?
- **Shape**: the entities and fields it adds or changes (types, required, unique, defaults),
  relations and what a delete does to children, the endpoints beyond CRUD, who may call them.
- **Rules**: what must never happen; what is a 409, a 403, a 422.
- **Placement**: part of the current milestone, the next version, or a change to work already
  planned? Does it replace or reorder anything?
- **Out of scope**: what this explicitly does not include.

Then read it back in at most eight short lines: what gets built, the rules, what is out of
scope, any `TBD`. Ask me if it is right, and correct it until I say yes.

Done when I confirmed the read-back and every question the planner's § Decide needs is answered
or marked `TBD` by me. Write down no answer I did not give.

## 2. Draft

Dispatch **`planner`** with the request, the answers verbatim and the confirmed read-back.
Check its draft against `issue-tracker.md` § How many issues and § Writing an issue, and trim
what exceeds them. If it reports a conflict with `specs/mission.md` or an ADR, show me the
conflict and stop: moving the line is my decision, and editing the mission is a separate request.

## 3. Approve

Show me the draft with its issue count, then ask: approve, change, or drop. Loop on changes
(re-dispatch `planner` when the placement changes; edit the draft yourself for wording).

## 4. Create

Only after I approve, in this order, with the commands in `docs/agents/issue-tracker.md`:

1. The milestone, if new.
2. Any new `area:*` label, and its archive file `.claude/archive/<area>.md` with a one-line
   purpose plus a row in `.claude/INDEX.md`.
3. Each phase parent issue, then each slice, linked as a sub-issue of its phase if it has one.
   Replace the draft's `#new-1` references with the real numbers in `Blocked by:` lines.
4. The changes to open issues, each with a comment saying what changed and why
   (`Decision (owner, YYYY-MM-DD): …`).
5. The questions I deferred, as `human` issues (`issue-tracker.md` § What goes where).

Done when every item of the approved draft maps to a real issue number or a recorded change.

## 5. Report

The milestone, each issue number with its title, the changes made, the first slice to run
with `/task <n>`, and which slices can run at the same time in other terminals. If you edited files in step 4, say which; do not commit them unless I ask.
