BACKEND_MAIN = cmd/api/main.go
BACKEND_BIN = ./bin/api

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