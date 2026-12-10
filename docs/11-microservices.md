# Microservices

gok assumes **one service = one binary = one bounded context that owns its data**.

## Several services in one repo

```bash
mkdir platform && cd platform
gok new users    --in . --port=8081 --db=mysql -y
gok new billing  --in . --port=8082 --db=pgsql -y
```

`--in` creates the service in that folder and also:
- adds it to `go.work`, so the services build together and share a local gok checkout;
- adds it to the folder's `docker-compose.yml` (when Docker files are on).

## Talking to each other

Call other services over HTTP. Protect internal routes with a shared key:

```go
var Module = gok.Module{Name: "invoice", Routes: Routes,
	Middleware: []web.Middleware{web.APIKey(os.Getenv("API_KEY"))}}
```

Keep the client for another service inside the action or module that needs it.
Never read another service's database.

## Deploying

`gok new --docker` adds a multi-stage `Dockerfile`. It builds a static binary and
runs `./app migrate && ./app serve`. Use `GET /up` for health checks, and configure
the service only through environment variables.
