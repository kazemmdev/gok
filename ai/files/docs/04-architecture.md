# Architecture

## Overview

One gok service: a single Go binary that serves a JSON API and runs its own
commands (`./app migrate`, `./app route:list`). It owns its data; other services
reach it only through its API.

## Layers

```
HTTP request
  └─ web router (recover, logger, CORS, module middleware)
       └─ handler.go   bind + validate the Input, call ONE action, write the envelope
            └─ actions.go   business rules; returns a Resource or an apperr
                 └─ orm     typed queries on the connection in ctx
                      └─ database (config/database.go, DB_CONNECTION)
```

- **handler** may use `web`, its module's actions and DTOs. Nothing else.
- **actions** may use `orm`, `apperr`, its own model, other modules' exported actions.
- **migrations** are the only place `schema` is used.
- Every response is `{"status": "Success", "payload": ...}` or
  `{"status": "Error", "message": ..., "errors": {...}}`.
- `bootstrap/app.go` is the only wiring point; there is no hidden registration.

## Deployment

`Dockerfile` builds a static binary; the container runs `./app migrate && ./app serve`.
Configuration is environment only (`.env` locally, real env vars in production).
`GET /up` is the health check.
