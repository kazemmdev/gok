# Testing

**Framework:** Go `testing` + `github.com/kazemmdev/gok/goktest`

**Run:** `go test ./...`

**What the tests need running:** nothing — `goktest` uses in-memory SQLite with every migration applied.

## Test first

Behaviour is built test first. A new module always is.

1. **Red.** Write the module's tests in `modules/<name>/<name>_test.go` from the
   task statement, before the code. Run them and see each one fail because the
   behaviour is missing: a compile error naming the missing package or
   function, a 404, a wrong status or payload.
2. **Green.** Write the least code that passes them. For a new module the test
   file exists already, so generate the rest without one:
   `gok make:model <Name> <fields...> -m -c`. Do not change the tests to get there.
3. **Refactor** with the tests green, then `bash scripts/check.sh`.

`/task` runs this as `tester` (red), then `builder` (green), then `reviewer`.
A test that passed before the code existed proves nothing about that code.

## What to test, in priority order

1. Actions with real branching: state changes, permission rules, conflicts (409), not found (404).
2. Each endpoint's success status and payload shape, plus one validation failure (422).
3. Anything touching money, time zones or a second database connection.

## Not worth testing

Layout, config files and seed data, unless they hold real logic. Generated CRUD
that nobody changed is covered by the module's tests.

## Rules

- `scripts/check.sh` runs the suite on every commit, so keep it fast enough that
  nobody wants to skip it.
- Prove database rules (unique, foreign keys) against the database, not a mock.
- MySQL-only behaviour: run the suite once against MySQL before relying on it.
- Tests must pass in any timezone, locale or order.
