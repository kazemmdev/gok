#!/usr/bin/env bash
# Deterministic invariant checks. Free, no LLM.
# Anything checkable by grep belongs here, not in an agent.
#
# Runs on every commit through .githooks/pre-commit. Set SKIP_TESTS=1 for the
# fast pass without the test suite.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1

# --- project settings ---------------------------------------------------
BUILD_CMD="go build ./..."
# .claude/ is left out: it holds the worktrees of other issues.
LINT_CMD='test -z "$(gofmt -l . | grep -v "^\.claude/" | tee /dev/stderr)" && go vet ./...'
TEST_CMD="go test ./..."
TEST_SERVICES_CMD=""  # goktest needs nothing running (in-memory SQLite)
TEST_SERVICES_HINT=""
# -------------------------------------------------------------------------

fail=0
say()  { printf '\n\033[1m== %s\033[0m\n' "$1"; }
bad()  { printf '\033[31mFAIL\033[0m %s\n' "$1"; fail=1; }
ok()   { printf '\033[32mok\033[0m   %s\n' "$1"; }
skip() { printf '\033[90mskip\033[0m %s\n' "$1"; }

run_step() { # name, command
  say "$1"
  if [ -z "$2" ]; then
    skip "no command configured"
  elif bash -c "$2"; then
    ok "$2"
  else
    bad "$1"
  fi
}

# name, message on failure, grep args... — fails when grep finds anything,
# and when grep itself errors (bad regex, missing directory): a check that
# cannot fail is worse than none. FORBID_ALLOW, a path-prefix regex, drops
# the hits it matches.
forbid() {
  local name="$1" msg="$2"
  shift 2
  say "$name"
  local hits rc
  hits=$(grep -rnE --exclude-dir=.claude "$@" 2>&1)
  rc=$?
  if [ "$rc" -gt 1 ]; then
    bad "$name: grep failed"
    printf '%s\n' "$hits"
    return
  fi
  if [ -n "${FORBID_ALLOW:-}" ] && [ -n "$hits" ]; then
    hits=$(printf '%s\n' "$hits" | grep -vE "^${FORBID_ALLOW}" || true)
  fi
  if [ -n "$hits" ]; then
    bad "$msg"
    printf '%s\n' "$hits"
  else
    ok "none"
  fi
}

# bootstrap:begin — /bootstrap deletes this block once the blanks are filled.
say "template filled in"
hits=$(grep -rlE '\{\{[A-Z][A-Z0-9_]*\}\}' CLAUDE.md .claude docs specs 2>/dev/null | grep -v '.claude/commands/bootstrap.md' || true)
if [ -n "$hits" ]; then
  bad "unfilled placeholders — run /bootstrap"
  printf '%s\n' "$hits"
else
  ok "no placeholders left"
fi
# bootstrap:end

run_step "build" "$BUILD_CMD"
run_step "lint (gofmt, go vet)" "$LINT_CMD"

# --- layering (CLAUDE.md "Layering rule") ---------------------------------

say "layering: handlers call actions, not orm/db/schema"
if ls modules/*/handler*.go >/dev/null 2>&1; then
  hits=$(grep -nE '\b(orm|db|schema)\.' modules/*/handler*.go || true)
  if [ -n "$hits" ]; then
    bad "data access in a handler — move it into an action"
    printf '%s\n' "$hits"
  else
    ok "handlers are thin"
  fi
else
  skip "no handlers yet"
fi

FORBID_ALLOW='\./database/migrations/' forbid "layering: schema only in database/migrations" \
  "schema used outside database/migrations" \
  --include='*.go' -e '"github.com/kazemmdev/gok/schema"' .

# Add the service's own invariant checks here, in the forbid shape (/bootstrap, /retro).

say "layering: modules use each other only through exported actions"
# Importing another module to call its actions is fine. Its Handler and the models in its
# model.go are not, and a dot import would hide which one is used.
module=$(awk '/^module /{print $2; exit}' go.mod 2>/dev/null)
hits=""
for f in modules/*/*.go; do
  [ -f "$f" ] || continue
  own=$(basename "$(dirname "$f")")
  while IFS= read -r import; do
    [ -n "$import" ] || continue
    other=$(printf '%s' "$import" | sed -E 's|.*/modules/([A-Za-z0-9_]+)".*|\1|')
    [ "$other" = "$own" ] && continue
    alias=$(printf '%s' "$import" | awk '{sub(/^import /, ""); print (NF > 1 && $1 !~ /^"/) ? $1 : ""}')
    if [ "$alias" = "." ]; then
      hits="$hits$f: dot import of modules/$other"$'\n'
      continue
    fi
    models=$(sed -nE 's/^type ([A-Z][A-Za-z0-9_]*) struct.*/\1/p' "modules/$other/model.go" 2>/dev/null | tr '\n' '|')
    found=$(grep -nE "(^|[^A-Za-z0-9_.])${alias:-$other}\.(${models}Handler)([^A-Za-z0-9_]|$)" "$f" | grep -vE '^[0-9]+:[[:space:]]*//' | sed "s|^|$f:|")
    [ -n "$found" ] && hits="$hits$found"$'\n'
  done < <(grep -hoE "([A-Za-z0-9_.]+[[:space:]]+)*\"$module/modules/[A-Za-z0-9_]+\"" "$f")
done
if [ -n "$hits" ]; then
  bad "another module's model or handler — call its exported actions"
  printf '%s' "$hits"
else
  ok "only exported actions"
fi

say "migrations are registered"
if [ -f database/migrations/migrations.go ]; then
  missing=""
  for v in $(grep -hoE '^var [A-Za-z0-9_]+ = migrate\.Migration' database/migrations/*.go | awk '{print $2}'); do
    grep -qE "^\s*$v,\s*$" database/migrations/migrations.go || missing="$missing $v"
  done
  [ -z "$missing" ] && ok "every migration is in migrations.All" || bad "not in migrations.All:$missing"
else
  skip "no database/migrations"
fi

# --- size caps: these files are read constantly, so growth costs money ---

cap() { # file, max lines, advice
  say "$1 under $2 lines"
  if [ -f "$1" ]; then
    n=$(wc -l < "$1")
    [ "$n" -le "$2" ] && ok "$n lines" || bad "$n lines — $3"
  else
    skip "no $1"
  fi
}
cap CLAUDE.md 150 "loaded on every request, trim it"
cap .claude/INDEX.md 80 "read at every task start; keep it a map, not content"

say "archive files under 5 KB"
big=0
for f in .claude/archive/*.md; do
  [ -f "$f" ] || continue
  n=$(wc -c < "$f")
  [ "$n" -le 5120 ] || { bad "$f is $n bytes — split it by area (CLAUDE.md: under 5 KB)"; big=1; }
done
[ "$big" -eq 0 ] && ok "all archive files fit"

say "pre-commit hook installed"
if [ "$(git config --get core.hooksPath 2>/dev/null)" = ".githooks" ]; then
  ok "core.hooksPath = .githooks"
else
  bad "commits are not gated — run \`bash scripts/setup-hooks.sh\`"
fi

# --- slowest last, so a typo fails in two seconds rather than ninety ------

say "tests"
if [ "${SKIP_TESTS:-0}" = "1" ]; then
  skip "SKIP_TESTS=1"
elif [ -z "$TEST_CMD" ]; then
  skip "no command configured"
elif [ -n "$TEST_SERVICES_CMD" ] && ! bash -c "$TEST_SERVICES_CMD" >/dev/null 2>&1; then
  bad "test services are not running — ${TEST_SERVICES_HINT:-start them}, or SKIP_TESTS=1"
elif bash -c "$TEST_CMD"; then
  ok "$TEST_CMD"
else
  bad "tests"
fi

echo
[ "$fail" -eq 0 ] && echo "All checks passed." || echo "Some checks failed."
exit "$fail"
