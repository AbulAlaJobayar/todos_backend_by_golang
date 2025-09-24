.PHONY: dev build test

BINARY_NAME=todos

## dev: Start development server with hot reload
dev:
	@echo "Starting Air (hot reload)..."
	air

## build: Production build
build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o ${BINARY_NAME} .

## test: Run tests
test:
	go test -v -race ./...

## deps: Download dependencies
deps:
	go mod download && go mod verify

## install-air: Install air (for CI/CD)
install-air:
	go install github.com/cosmtrek/air@latest