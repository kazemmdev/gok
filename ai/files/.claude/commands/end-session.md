---
description: Write where you got to on the issue, so the next session can start clean
allowed-tools: Agent, Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git branch:*), Bash(gh issue view:*)
---

Record this session on its issue so the next one can start from `/clear` instead of
inheriting this context.

1. `git branch --show-current`, `git status --short`, `git diff --stat`. The issue number is
   in the branch name; if it is not, ask me which issue.
2. Dispatch **`scribe`** with a factual summary: what is done, what is half-done and where
   the loose end is, the next concrete action, real blockers, and any decision I made this
   session. It writes a progress comment (or closes the issue if the work is complete and
   committed).
3. Route anything that is not "where I am and what is next" elsewhere:
   - a rule future work must follow → the archive file, in the next commit;
   - a decision with alternatives → an ADR;
   - a new feature or a change of plan that came up → tell me to run `/plan`;
   - something a test or a comment next to the code already shows → nowhere.

Do not commit unless I ask. Then tell me it is safe to `/clear`.
