#!/usr/bin/env bash
# End-to-end check of the whole toolchain: build the CLI, create a service,
# generate modules, migrate, serve, call the API, roll back, run the service's
# tests and its AI check script.
#
#   bash scripts/e2e.sh                       # SQLite
#   E2E_DRIVER=mysql E2E_DB_URL=mysql://root:secret@127.0.0.1:3306/e2e bash scripts/e2e.sh
#   E2E_DRIVER=pgsql E2E_DB_URL='postgres://postgres:secret@127.0.0.1:5432/e2e?sslmode=disable' bash scripts/e2e.sh
set -euo pipefail
GOK_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
PORT="${E2E_PORT:-8765}"
SERVER_PID=""
cleanup() { [ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null; rm -rf "$WORK"; }
trap cleanup EXIT

step() { printf '\n\033[1m== %s\033[0m\n' "$1"; }
fail() { printf '\033[31mFAIL\033[0m %s\n' "$1"; exit 1; }
expect() { # description, actual, expected
  [ "$2" = "$3" ] && printf '\033[32mok\033[0m   %s\n' "$1" || fail "$1: got '$2', want '$3'"
}
json() { python3 -c "import sys,json; d=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }

step "build the gok CLI"
go build -o "$WORK/gok" "$GOK_ROOT/cmd/gok"
GOK="$WORK/gok"

step "gok new"
cd "$WORK"
"$GOK" new demo --module example.com/demo --db "${E2E_DRIVER:-sqlite}" --port "$PORT" --docker --ai --git --gok-path "$GOK_ROOT" -y >/dev/null
cd demo
if [ -n "${E2E_DB_URL:-}" ]; then
  echo "DB_URL=$E2E_DB_URL" >> .env
fi

step "generators"
"$GOK" make:module Category name:string:unique >/dev/null
"$GOK" make:module Post title:string body:text:nullable status:string=20:default=draft views:int:default=0 \
  price:decimal=10,2 published_at:timestamp:nullable meta:json category_id:foreign:nullable >/dev/null
"$GOK" make:action Post Publish >/dev/null
"$GOK" make:migration add_slug_to_posts_table slug:string:nullable:unique >/dev/null
"$GOK" make:command report:send --description="Send the report" >/dev/null
"$GOK" make:seeder Post >/dev/null
"$GOK" make:middleware RequireAdmin >/dev/null
go build ./... && go vet ./...
expect "gofmt clean" "$(gofmt -l .)" ""

step "migrate"
"$GOK" migrate:fresh >/dev/null
expect "four migrations ran" "$("$GOK" migrate:status | grep -c ' 1$')" "4"

step "serve and call the API"
go build -o app .
./app serve >"$WORK/server.log" 2>&1 &
SERVER_PID=$!
for _ in $(seq 1 50); do curl -s "localhost:$PORT/up" >/dev/null && break; sleep 0.2; done
B="localhost:$PORT/api/v1/posts"

expect "health" "$(curl -s "localhost:$PORT/up" | json 'd["payload"]["status"]')" "ok"
r=$(curl -s -w '\n%{http_code}' -X POST "$B" -d '{"title":"Hello","price":12.5,"meta":{"a":1}}')
expect "create 201" "$(tail -1 <<<"$r")" "201"
ID=$(head -1 <<<"$r" | json 'd["payload"]["id"]')
expect "default applied" "$(head -1 <<<"$r" | json 'd["payload"]["status"]')" "draft"
expect "show" "$(curl -s "$B/$ID" | json 'd["payload"]["title"]')" "Hello"
expect "list total" "$(curl -s "$B?page=1&per_page=5" | json 'd["payload"]["meta"]["total"]')" "1"
expect "search miss" "$(curl -s "$B?search=nothing" | json 'len(d["payload"]["data"])')" "0"
expect "update" "$(curl -s -X PUT "$B/$ID" -d '{"title":"Changed","price":1}' | json 'd["payload"]["title"]')" "Changed"
expect "validation 422" "$(curl -s -o /dev/null -w '%{http_code}' -X POST "$B" -d '{}')" "422"
expect "validation message" "$(curl -s -X POST "$B" -d '{}' | json 'd["errors"]["title"]')" "is required"
expect "bad json 400" "$(curl -s -o /dev/null -w '%{http_code}' -X POST "$B" -d '{oops')" "400"
expect "delete" "$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$B/$ID")" "200"
expect "gone 404" "$(curl -s "$B/$ID" | json 'd["message"]')" "post not found."
expect "unknown route" "$(curl -s -o /dev/null -w '%{http_code}' "localhost:$PORT/nope")" "404"

A="localhost:$PORT/api/v1/auth"
expect "register 201" "$(curl -s -o /dev/null -w '%{http_code}' -X POST "$A/register" -d '{"name":"Ada","email":"Ada@example.com","password":"long enough"}')" "201"
expect "email taken 422" "$(curl -s -o /dev/null -w '%{http_code}' -X POST "$A/register" -d '{"name":"Ada","email":"ada@example.com","password":"long enough"}')" "422"
expect "wrong password 401" "$(curl -s -o /dev/null -w '%{http_code}' -X POST "$A/login" -d '{"email":"ada@example.com","password":"not it at all"}')" "401"
TOKEN=$(curl -s -X POST "$A/login" -d '{"email":"ada@example.com","password":"long enough"}' | json 'd["payload"]["token"]')
expect "me with a token" "$(curl -s "$A/me" -H "Authorization: Bearer $TOKEN" | json 'd["payload"]["email"]')" "ada@example.com"
expect "me without one 401" "$(curl -s -o /dev/null -w '%{http_code}' "$A/me")" "401"
kill "$SERVER_PID"; wait "$SERVER_PID" 2>/dev/null || true; SERVER_PID=""

step "rollback"
"$GOK" migrate:rollback >/dev/null
expect "pending after rollback" "$("$GOK" migrate:status | grep -c 'pending')" "4"
"$GOK" route:list >/dev/null

step "service tests"
go test ./... >/dev/null

step "AI check script"
git add -A >/dev/null
out=$(SKIP_TESTS=0 bash scripts/check.sh 2>&1 || true)
expect "only the bootstrap placeholders fail" "$(grep -c 'FAIL' <<<"$out")" "1"
grep -q 'unfilled placeholders' <<<"$out" || fail "expected the placeholder check to be the failure"

step "parallel tasks"
git -c user.name=e2e -c user.email=e2e@example.com -c core.hooksPath=/dev/null commit -qm "base"
git branch -M main
wt=.claude/worktrees/10
git worktree add -q --no-track -b feat/10-tags "$wt" main
(cd "$wt" && "$GOK" make:module Tag name:string >/dev/null && go build ./...)
expect "worktrees stay out of git status" "$(git status --short | grep -c worktrees || true)" "0"
printf 'package tag\nvar   x=1\n' > "$wt/modules/tag/unformatted.go"
expect "checks ignore other worktrees" "$(bash scripts/check.sh 2>&1 | grep -c 'FAIL')" "1"

step "AI update"
expect "a new service is up to date" "$("$GOK" ai:update | grep -c 'nothing to update')" "1"
echo "# ours" >> .claude/agents/reviewer.md
expect "a changed agent is kept" "$("$GOK" ai:update | grep -c 'kept .*reviewer.md')" "1"

step "AI hooks, as .claude/settings.json calls them"
hook() { # event, matcher, stdin
  python3 -c "import json,sys; print(next(h['hooks'][0]['command'] for h in json.load(open('.claude/settings.json'))['hooks'][sys.argv[1]] if h['matcher']==sys.argv[2]))" "$1" "$2" > "$WORK/hook.sh"
  PATH="${HOOK_PATH:-$WORK:$PATH}" /bin/bash "$WORK/hook.sh" <<<"$3"
}
bash_call() { python3 -c "import json,sys; print(json.dumps({'hook_event_name':'PreToolUse','tool_name':'Bash','cwd':sys.argv[1],'tool_input':{'command':sys.argv[2]}}))" "$PWD/$wt" "$1"; }
expect "an agent may push its issue branch" "$(hook PreToolUse Bash "$(bash_call 'git push -u origin HEAD')")" ""
expect "but not main" "$(hook PreToolUse Bash "$(bash_call 'git push origin HEAD:main')" | json 'd["hookSpecificOutput"]["permissionDecision"]')" "deny"
expect "nor merge" "$(hook PreToolUse Bash "$(bash_call 'gh pr merge 1')" | json 'd["hookSpecificOutput"]["permissionDecision"]')" "deny"
code=0; HOOK_PATH=/usr/bin:/bin hook PreToolUse Bash "$(bash_call 'ls')" >/dev/null 2>&1 || code=$?
expect "without gok the command is blocked" "$code" "2"
expect "a worker without a report goes back" "$(hook SubagentStop 'builder|tester' '{"hook_event_name":"SubagentStop","agent_type":"builder","last_assistant_message":"done"}' | json 'd["decision"]')" "block"

printf '\n\033[32mAll end-to-end checks passed.\033[0m\n'
