# Crawlify: Web scraping app

Give it a website address and get the items on that page as an Excel or JSON file. This is the API, written in Go.

## Run

Needs Go 1.27, Docker and Chrome.

```bash
cp .env.example .env
make db-up
make migrate-up
make run
```

Runs on `http://localhost:8080`.

## Run with Docker

```bash
cp .env.example .env
docker compose up -d --build
```
