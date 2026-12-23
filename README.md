# Crawlify

## Quick Start

```bash
cp .env.example .env
make run
```

For live reload:

```bash
air
```

## Commands

```bash
make build   # Build binary to bin/api
make run     # Build and run the server
make vet     # Run go vet ./...
make test    # Run go test -race ./...
make clean   # Remove build artifacts
```
