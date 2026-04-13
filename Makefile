BINARY   := drone-api
CMD_PATH := ./cmd/main.go

.PHONY: build run test wire tidy

## build: compile the binary
build:
	go build -ldflags="-s -w" -o $(BINARY) $(CMD_PATH)

## run: run the application directly (no binary produced)
run:
	go run $(CMD_PATH)

## test: run all unit tests with verbose output
test:
	go test -v -race ./...

## wire: regenerate wire_gen.go from wire.go
wire:
	go run github.com/google/wire/cmd/wire gen ./internal/infrastructure/...

## tidy: download and tidy module dependencies
tidy:
	go mod tidy
