# Testing

**Framework:** Go `testing` + `github.com/kazemmdev/gok/goktest`

**Run:** `go test ./...`

**What the tests need running:** nothing — `goktest` uses in-memory SQLite with every migration applied.

## What to test, in priority order

1. Actions with real branching: state changes, permission rules, conflicts (409), not found (404).
2. Each endpoint's success status and payload shape, plus one validation failure (422).
3. Anything touching money, time zones or a second database connection.

## Not worth testing

Layout, config files and seed data, unless they hold real logic. Generated CRUD
that nobody changed is covered by the generated test.

## Rules

- `scripts/check.sh` runs the suite on every commit, so keep it fast enough that
  nobody wants to skip it.
- Prove database rules (unique, foreign keys) against the database, not a mock.
- MySQL-only behaviour: run the suite once against MySQL before relying on it.
- Tests must pass in any timezone, locale or order.
