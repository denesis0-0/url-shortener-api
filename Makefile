DC ?= docker-compose
POSTGRES_CONTAINER ?= url-shortener-postgres
REDIS_CONTAINER ?= url-shortener-redis

.PHONY: up down restart logs ps migrate run test test-storage test-cache fmt tidy clean redis-cli psql

up:
	$(DC) up --build -d

down:
	$(DC) down

restart:
	$(DC) down
	$(DC) up --build -d

logs:
	$(DC) logs -f

ps:
	$(DC) ps

migrate:
	docker exec -i $(POSTGRES_CONTAINER) psql -U shortener -d shortener < migrations/001_create_links.sql

run:
	go run ./cmd/api

test:
	go test ./...

test-storage:
	go test ./internal/storage -v

test-cache:
	go test ./internal/cache -v

fmt:
	gofmt -w cmd internal

tidy:
	go mod tidy

redis-cli:
	docker exec -it $(REDIS_CONTAINER) redis-cli

psql:
	docker exec -it $(POSTGRES_CONTAINER) psql -U shortener -d shortener

clean:
	$(DC) down --remove-orphans