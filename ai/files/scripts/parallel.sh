#!/usr/bin/env bash
# One worktree per issue, so several /task sessions can run side by side.
#
#   bash scripts/parallel.sh                  fetch, then list the branches in flight:
#                                             files changed, conflicts with HEAD
#   bash scripts/parallel.sh start <branch>   make (or find) the issue's worktree
#   bash scripts/parallel.sh open             open every task in one VS Code window
#   bash scripts/parallel.sh clean            remove worktrees whose work is on main
#
# <branch> is feat|fix|chore/<issue>-<short-title>. Needs git 2.38+ for conflicts.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1

die() { printf '%s\n' "$1" >&2; exit 1; }

PREFIX=$(git rev-parse --show-prefix) || exit 1 # the service's folder in a monorepo
ROOT=$(git worktree list --porcelain | sed -n '1s/^worktree //p')
ISSUE_BRANCH='^(feat|fix|chore)/[0-9]+-'

if git remote get-url origin >/dev/null 2>&1; then
  GIT_TERMINAL_PROMPT=0 git fetch --quiet --prune origin ||
    echo "warning: git fetch failed, origin may be out of date" >&2
fi

# The newer of main and origin/main; main when they have diverged.
BASE=main
if git rev-parse -q --verify origin/main >/dev/null; then
  if ! git rev-parse -q --verify refs/heads/main >/dev/null ||
    git merge-base --is-ancestor main origin/main; then
    BASE=origin/main
  fi
fi
git rev-parse -q --verify "$BASE^{commit}" >/dev/null || die "no commit on main yet"

WORKSPACE="$ROOT/.claude/worktrees/tasks.code-workspace"

# Keeps worktrees out of `git status` without touching the service's .gitignore.
hide_worktrees() {
  local exclude
  exclude="$(git rev-parse --git-common-dir)/info/exclude"
  mkdir -p "$(dirname "$exclude")" "$ROOT/.claude/worktrees"
  grep -qxF '.claude/worktrees/' "$exclude" 2>/dev/null || echo '.claude/worktrees/' >>"$exclude"
}

# One VS Code folder per issue worktree, after the main checkout. VS Code
# follows the file, so a task that starts shows up in the open window.
write_workspace() {
  local b wt n tmp
  hide_worktrees
  tmp=$(mktemp "$WORKSPACE.XXXXXX") || return
  {
    printf '{\n  "folders": [\n    { "name": "main checkout", "path": "../.." }'
    for b in $(branches); do
      wt=$(worktree_of "$b")
      [ -n "$wt" ] && [ "$wt" != "$ROOT" ] && [ -d "$wt" ] || continue
      n=${b#*/}
      printf ',\n    { "name": "#%s %s", "path": "%s" }' "${n%%-*}" "${n#*-}" "${wt#"$ROOT/.claude/worktrees/"}"
    done
    printf '\n  ],\n  "settings": {\n    "files.exclude": { ".claude/worktrees": true },\n    "scm.alwaysShowRepositories": true\n  }\n}\n'
  } >"$tmp"
  if cmp -s "$tmp" "$WORKSPACE"; then rm -f "$tmp"; else mv "$tmp" "$WORKSPACE"; fi
}

# Local issue branches, then those only on origin.
branches() {
  {
    git for-each-ref --format='%(refname:short)' refs/heads
    git for-each-ref --format='%(refname:short)' refs/remotes/origin | sed 's|^origin/||'
  } | grep -E "$ISSUE_BRANCH" | awk '!seen[$0]++'
}

ref_of() {
  if git rev-parse -q --verify "refs/heads/$1" >/dev/null; then echo "$1"; else echo "origin/$1"; fi
}

worktree_of() {
  git worktree list --porcelain |
    awk -v b="branch refs/heads/$1" '/^worktree /{p=substr($0,10)} $0==b{print p}'
}

# Merging it would change nothing. Also sees squash merges.
landed() {
  local tree
  tree=$(git merge-tree --write-tree "$BASE" "$1" 2>/dev/null) &&
    [ "$tree" = "$(git rev-parse "$BASE^{tree}")" ]
}

# Nothing has happened on the branch since it was created.
just_started() {
  [ "$(git reflog show --format=%h "refs/heads/$1" -- 2>/dev/null | wc -l)" -le 1 ]
}

list() {
  local current b ref wt files out rc found=0
  current=$(git branch --show-current)
  for b in $(branches); do
    [ "$b" = "$current" ] && continue
    ref=$(ref_of "$b")
    wt=$(worktree_of "$b")
    files=$(
      {
        git diff --name-only "$BASE...$ref"
        [ -n "$wt" ] && git -C "$wt" status --porcelain -uall | cut -c4-
      } | sort -u
    )
    if landed "$ref" && { [ -z "$wt" ] || { [ -z "$(git -C "$wt" status --porcelain)" ] && ! just_started "$b"; }; }; then
      [ -n "$wt" ] && echo "$b: on main, worktree left over (bash scripts/parallel.sh clean)"
      continue
    fi
    found=1
    echo "$b"
    echo "  worktree: ${wt:-none on this machine}"
    if [ -n "$files" ]; then printf '%s\n' "$files" | sed 's/^/  changes: /'; else echo "  changes: none yet"; fi
    out=$(git merge-tree --write-tree --name-only --no-messages HEAD "$ref" 2>/dev/null)
    rc=$?
    case $rc in
      0) echo "  merge with HEAD: clean" ;;
      1) printf '%s\n' "$out" | sed 1d | sort -u | sed 's/^/  merge with HEAD: CONFLICT /' ;;
      *) echo "  merge with HEAD: unknown (needs git 2.38+)" ;;
    esac
  done
  [ "$found" -eq 1 ] || echo "no other issue in flight"
}

start() {
  local branch="$1" n existing wt
  [[ "$branch" =~ $ISSUE_BRANCH ]] || die "branch must look like feat/12-short-title, got '$branch'"
  git check-ref-format --branch "$branch" >/dev/null || exit 1
  n=${branch#*/}
  n=${n%%-*}
  existing=$(branches | grep -E "^[a-z]+/$n-" | head -1)
  [ -n "$existing" ] && branch=$existing
  wt=$(worktree_of "$branch")
  if [ -n "$wt" ]; then
    echo "existing: $branch"
    echo "$wt"
    return
  fi

  hide_worktrees
  wt="$ROOT/.claude/worktrees/$n"
  if [ -n "$existing" ]; then
    git worktree add --quiet "$wt" "$branch" >&2 || exit 1
    echo "existing: $branch"
  else
    git worktree add --quiet --no-track -b "$branch" "$wt" "$BASE" >&2 || exit 1
    echo "new: $branch from $BASE"
  fi
  # .env is not tracked, so a fresh worktree has none.
  if [ -f "$ROOT/$PREFIX.env" ] && [ ! -e "$wt/$PREFIX.env" ]; then
    cp "$ROOT/$PREFIX.env" "$wt/$PREFIX.env"
  fi
  write_workspace
  echo "$wt"
}

clean() {
  local b wt here
  here=$(git rev-parse --show-toplevel)
  for b in $(branches); do
    wt=$(worktree_of "$b")
    [ -n "$wt" ] && [ "$wt" != "$ROOT" ] && [ "$wt" != "$here" ] || continue
    just_started "$b" && continue
    landed "$b" || continue
    # git refuses when the worktree has uncommitted files. The branch stays.
    git worktree remove "$wt" && echo "removed $wt ($b is on main)"
  done
}

open_editor() {
  write_workspace
  if command -v code >/dev/null 2>&1; then
    code "$WORKSPACE"
  else
    echo "no \`code\` command: in VS Code, use File > Open Workspace from File"
  fi
  echo "$WORKSPACE"
}

case "${1:-list}" in
  list) write_workspace; list ;;
  open) open_editor ;;
  start) start "${2:-}" ;;
  clean) clean; write_workspace ;;
  *) die "usage: parallel.sh [list | start <branch> | open | clean]" ;;
esac
