-include .env
export

BACKEND_MAIN = cmd/api/main.go
BACKEND_BIN = ./bin/api

MIGRATIONS_DIR = ./migrations
DATABASE_URL = postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=${POSTGRES_SSLMODE}

dev: backend-dev
build: backend-build
run: backend-run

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