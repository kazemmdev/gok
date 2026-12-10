.PHONY: run build test vet fmt migrate rollback fresh status routes

run:          ## start the API
	go run .
build:        ## compile to bin/app
	CGO_ENABLED=0 go build -o bin/app .
test:
	go test ./...
vet:
	go vet ./...
fmt:
	gofmt -w .
migrate:
	go run . migrate
rollback:
	go run . migrate:rollback
fresh:        ## drop everything, migrate and seed
	go run . migrate:fresh --seed
status:
	go run . migrate:status
routes:
	go run . route:list
