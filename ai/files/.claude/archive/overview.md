# Overview

{{SERVICE_BOUNDARY}}

Area rules live in their own files (see `INDEX.md`); this file holds only what applies
everywhere.

## Architecture

One gok service: a single Go binary that serves a JSON API and runs its own commands
(`./app migrate`, `./app route:list`). It owns its data; other services reach it only through
its API.

```
HTTP request
  └─ web router (recover, logger, CORS, module middleware)
       └─ handler.go   bind + validate the Input, call ONE action, write the envelope
            └─ actions.go   business rules; returns a Resource or an apperr
                 └─ orm     typed queries on the connection in ctx
                      └─ database (config/database.go, DB_CONNECTION)
```

- Every response is `{"status": "Success", "payload": ...}` or
  `{"status": "Error", "message": ..., "errors": {...}}`.
- `bootstrap/app.go` is the only wiring point; there is no hidden registration.
- `Dockerfile` builds a static binary; the container runs `./app migrate && ./app serve`.
  Configuration is environment only. `GET /up` is the health check.

## Planning rule

A version is a milestone; a phase is a parent issue that ships in one milestone; a slice is an
issue small enough for one `/task` session, under a phase unless it is the whole feature. A
phase lists its generator commands. Build nothing ahead of its milestone.

## Verification

- `scripts/check.sh` is the local gate and the pre-commit hook.
- Required coverage: `docs/agents/testing.md`.
- MySQL- or Postgres-only behaviour: run the suite once against that driver before relying
  on it.

## Review checklist

Invariants no grep can check, specific to this service. `reviewer` applies each line to every
hunk, on top of its built-in list. `/retro` adds lines here.

{{REVIEW_CHECKS}}

## Gotchas

Facts that cost time when re-derived and have no better home (a test, a comment next to the
code). One line each.
