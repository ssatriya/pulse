.PHONY: up down test test-race

up:
	docker compose up -d --wait

down:
	docker compose down -v

run-%:
	go build -a bin/$* ./cmd/$*
	exec bin/$*

test:
	go test ./...

test-race:
	go test -race ./...
