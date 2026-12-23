.PHONY: help build run test vet clean

help:
	@echo "Available commands:"
	@echo "  make build - Build the application binary"
	@echo "  make run   - Build and start the application"
	@echo "  make test  - Run the unit tests with the race detector"
	@echo "  make vet   - Run go vet"
	@echo "  make clean - Remove the build artifacts"

build:
	@go build -o bin/api ./cmd/api

run: build
	@./bin/api

test:
	@go test -race ./...

vet:
	@go vet ./...

clean:
	@rm -rf bin tmp

