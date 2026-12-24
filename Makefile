-include .env
export

BACKEND_MAIN = cmd/api/main.go
BACKEND_BIN = ./bin/api

MIGRATIONS_DIR = ./migrations
DATABASE_URL = postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=${POSTGRES_SSLMODE}

FRONTEND = bun --cwd ./frontend

dev:
	@trap 'kill 0' INT TERM; \
	$(MAKE) backend-dev & \
	$(MAKE) frontend-dev & \
	wait

build: backend-build frontend-build

run: build
	@trap 'kill 0' INT TERM; \
	$(MAKE) backend-run & \
	$(MAKE) frontend-start & \
	wait

# backend
backend-dev:
	air -c .air.toml

backend-build: backend-clean fmt tidy
	go build -o $(BACKEND_BIN) $(BACKEND_MAIN)

backend-run:
	$(BACKEND_BIN)

backend-clean: 
	rm -rf ./bin ./tmp

tidy:
	go mod tidy

fmt:
	go fmt ./...

# frontend
frontend-dev:
	$(FRONTEND) dev

frontend-build:
	$(FRONTEND) build

frontend-start:
	$(FRONTEND) start

frontend-lint:
	$(FRONTEND) lint

frontend-format:
	$(FRONTEND) format

frontend-typecheck:
	$(FRONTEND) typecheck

# docker
up:
	docker compose up -d

down:
	docker compose down

dlogs:
	docker compose logs -f

# migrations
sqlc:
	sqlc generate
	
migrate:
	goose -dir $(MIGRATIONS_DIR) create $(name) sql

migrate-status:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

migrate-up:	
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down