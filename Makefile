DB_URL ?= postgres://ebayar:ebayar-dev@127.0.0.1:5433/ebayar?sslmode=disable

.PHONY: db-up db-down seed run test lint

db-up:      ## start PostgreSQL (migrations run on first start)
	docker compose up -d db

db-down:
	docker compose down -v

seed:       ## load docs/sample-data.json equivalents
	psql "$(DB_URL)" -f scripts/seed.sql

run:
	DATABASE_URL="$(DB_URL)" go run ./cmd/api

test:
	TEST_DATABASE_URL="$(DB_URL)" go test -race ./...

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run gofmt" && exit 1)
	go vet ./...
