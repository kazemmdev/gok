# Testing reference

What a test worth keeping looks like in this service. `builder` and `tester` read this before
writing a test.

**Framework:** Go `testing` + `github.com/kazemmdev/gok/goktest`. **Run:** `go test ./...`.
Nothing needs to be running: `goktest.New(t, bootstrap.App())` gives each test a fresh
in-memory SQLite database with every migration applied.

## Required coverage

When the diff touches one of these, a test covers it:

- **Every endpoint**: its success status and payload shape, plus one validation failure (422).
- **Rules with branching**: state changes, conflicts (409), not found (404).
- **Authorisation**: a caller without the right token, key or ownership gets 401/403/404, and
  user B never reads or changes user A's rows.
- **Migrations**: Down undoes Up (`gok migrate:rollback` then `gok migrate` stays green).
- **Money, time zones, a second database connection**: the boundaries, not just the happy path.

{{EXTRA_COVERAGE}}

## Test-first: red → green

Behaviour is built test first, one vertical slice at a time:

1. **Name the seams**: the public boundaries the tests sit at. Here that is an endpoint through
   HTTP, or an exported action called with `app.Ctx()` when HTTP adds nothing.
2. Write one failing test at one seam and watch it go **red** for the reason you expect: a
   compile error naming the missing package or function, a 404, a wrong status or payload.
3. Write only enough code to make it **green**. Repeat with the next behaviour.

For a new module, write `modules/<name>/<name>_test.go` first, then generate everything else
around it: `gok make:model <Name> <fields...> -m -c` (the test file is left untouched).
A test that passed before the code existed proves nothing about that code.

## A good test

It verifies behaviour through a public interface and reads like a specification ("rejects an
expired token"). It survives a refactor because it does not care about internal structure.

- Prove database rules (unique, foreign keys) against the database, never a mock.
- Expected values come from an independent source (a literal, a worked example, the issue),
  never recomputed the way the code computes them.
- Mock only system boundaries: another service's API, time, randomness.
- Name each test after the behaviour, not the input. Cover the boundaries: empty input, the
  wrong length, the value that crosses midnight.
- A test that only passes in one timezone, locale or order is a bug in the test.

## Not worth testing

Layout, config files and seed data, unless they hold real logic. Generated CRUD nobody changed
is covered by the module's own tests.
