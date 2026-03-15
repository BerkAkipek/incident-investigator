.DEFAULT_GOAL := help

COMPOSE := docker compose
SERVICE := postgres
DB_NAME := incident_investigator
DB_USER := postgres
DB_PASSWORD := postgres
MIGRATIONS := $(sort $(wildcard migrations/*.sql))

.PHONY: help dev db-up up down restart logs ps wait-db migrate run test test-db fmt tidy db-shell clean

help:
	@printf '%s\n' \
		'Available targets:' \
		'  make dev       Start Postgres, wait for readiness, run migrations, and start the API' \
		'  make db-up     Start Postgres, wait for readiness, and run migrations' \
		'  make up        Start Postgres in the background' \
		'  make down      Stop and remove compose services' \
		'  make restart   Restart Postgres' \
		'  make logs      Follow Postgres logs' \
		'  make ps        Show compose service status' \
		'  make wait-db   Wait until Postgres is healthy' \
		'  make migrate   Apply all SQL files in migrations/' \
		'  make run       Start the Go API locally' \
		'  make test      Run Go tests' \
		'  make test-db   Start Postgres, run migrations if needed, and execute DB smoke tests' \
		'  make fmt       Format Go code' \
		'  make tidy      Tidy Go modules' \
		'  make db-shell  Open a psql shell inside the Postgres container' \
		'  make clean     Stop services and remove the Postgres volume'

dev: db-up run

db-up: up wait-db migrate

up:
	$(COMPOSE) up -d $(SERVICE)

down:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart $(SERVICE)

logs:
	$(COMPOSE) logs -f $(SERVICE)

ps:
	$(COMPOSE) ps

wait-db:
	@printf 'Waiting for Postgres to become healthy'
	@until $(COMPOSE) exec -T $(SERVICE) pg_isready -U $(DB_USER) -d $(DB_NAME) >/dev/null 2>&1; do \
		printf '.'; \
		sleep 1; \
	done
	@printf '\n'

migrate:
	@set -e; \
	for file in $(MIGRATIONS); do \
		printf 'Applying %s\n' "$$file"; \
		$(COMPOSE) exec -T \
			-e PGPASSWORD=$(DB_PASSWORD) \
			$(SERVICE) \
			psql -U $(DB_USER) -d $(DB_NAME) -v ON_ERROR_STOP=1 -f - < "$$file"; \
	done

run:
	go run ./cmd/api

test:
	go test ./...

test-db: db-up
	DATABASE_SMOKE_TEST=1 go test ./internal/database ./internal/events -count=1

fmt:
	go fmt ./...

tidy:
	go mod tidy

db-shell:
	$(COMPOSE) exec \
		-e PGPASSWORD=$(DB_PASSWORD) \
		$(SERVICE) \
		psql -U $(DB_USER) -d $(DB_NAME)

clean:
	$(COMPOSE) down -v
