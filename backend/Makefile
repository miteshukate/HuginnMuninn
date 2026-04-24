.PHONY: build run test lint fmt tidy

build:
	go build -o bin/dms-api ./cmd/dms-api

run:
	go run ./cmd/dms-api

test:
	go test ./...

test-integration:
	go test ./... -tags=integration

test-contract:
	go test ./tests/contract/...

lint:
	go vet ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

