# Getting started

gok is a small framework for **JSON API microservices** in Go, shaped like Laravel:
one command creates a service, generators write the boilerplate, and business
code lives in small feature modules.

## Install

```bash
go install github.com/kazemmdev/gok/cmd/gok@latest
```

Until gok is published, build it from a checkout and point new services at it:

```bash
cd ~/src/gok && go install ./cmd/gok
export GOK_PATH=~/src/gok        # gok new adds a replace directive to this path
```

## Create a service

```bash
gok new billing          # asks: module path, database, port, user module, Docker, AI setup, git
cd billing
gok make:module Invoice number:string:unique total:decimal=12,2 paid_at:timestamp:nullable
gok migrate
gok serve                # http://localhost:8080/up
```

`gok new -y --db=mysql --port=8081 --no-ai` skips the questions. `--db` is the
default connection's driver: `sqlite`, `mysql`, `mariadb` or `pgsql`.

## Try it

```bash
curl -X POST localhost:8080/api/v1/invoices -d '{"number":"INV-1","total":120}'
curl localhost:8080/api/v1/invoices
```

Every response is an envelope:

```json
{"status": "Success", "payload": {...}}
{"status": "Error", "message": "The given data was invalid.", "errors": {"number": "is required"}}
```

Next: [the structure of a service](02-structure.md).
