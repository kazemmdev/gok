---
description: Bring a finished issue branch up to date with main, so its pull request merges without conflicts
argument-hint: "<issue number>"
allowed-tools: Read, Edit, Grep, Glob, EnterWorktree, ExitWorktree, Bash(bash scripts/check.sh), Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*), Bash(git merge:*), Bash(git fetch:*), Bash(git worktree:*), Bash(git branch:*), Bash(git push -u origin:*), Bash(gofmt:*), Bash(gh issue view:*)
---

Merge the latest main into the branch of issue `#$ARGUMENTS`. With no argument, use the
current branch's issue.

1. **Enter its worktree** as `.claude/commands/task.md` § 3 does, steps 1–4. No branch for the
   issue → stop and say so. Uncommitted files → stop and show them: that
   task is not finished.
2. **Merge.** `git merge --no-edit origin/main`, or `main` when the local one is ahead.
3. **Resolve.** In a file both sides only add to (`docs/agents/issue-tracker.md` § Running in
   parallel), keep every entry from both sides, then `gofmt -w` it. For any other conflict,
   read the issues behind both changes; when both behaviours cannot be kept as they are, run
   `git merge --abort` and show me the conflict with your recommendation.
4. **Check.** `bash scripts/check.sh`, also after a clean merge: two changes can merge cleanly
   and still break each other. Done when it passes and the merge is committed.
5. **Push.** `git push -u origin <branch>`, when the branch has a pull request.
6. `ExitWorktree` with `keep`. Tell me what came in, what you resolved, and that the pull
   request is up to date.
