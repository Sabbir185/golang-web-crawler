# Crawlify API

Give it a website address. It finds the items on that page, collects them in the background and returns an Excel or JSON file.

The website lives in its own project: `../crawling-web`.

## Quick start

Needs Go 1.27, Docker, and Chrome or Chromium for pages that build their content with JavaScript.

```bash
cp .env.example .env      # set POSTGRES_PASSWORD, and the same password in DATABASE_URL
make db-up
make migrate-up
make run
```

The API listens on `http://localhost:8080`. `make help` lists every command.

## How a job works

1. **Check the site.** Read `robots.txt` and the page. If the site refuses or cannot be reached, try another source, described below.
2. **Find the items.** Collect item links from the list page and the pages after it. A single item page also works.
3. **Choose how to read.** Plain requests are used when they return the full item. Otherwise the pages are opened in headless Chrome, which is slower.
4. **Collect.** Read the pages a few at a time, with a pause between requests to the same site. Fields a page does not have are left out.
5. **Export.** The file is built from the database when it is downloaded.

A job survives a restart and continues with the items that are left.

## API

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/v1/limits` | Current limits |
| POST | `/api/v1/jobs` | Start a job |
| GET | `/api/v1/jobs/{id}` | Status, progress and source |
| GET | `/api/v1/jobs/{id}/records` | First 50 items |
| GET | `/api/v1/jobs/{id}/export?format=xlsx` | Download the file, `xlsx` or `json` |
| POST | `/api/v1/jobs/{id}/cancel` | Stop the job |

Only `reference_url` is required:

```bash
curl -X POST http://localhost:8080/api/v1/jobs -H 'Content-Type: application/json' \
  -d '{"reference_url": "https://books.toscrape.com/"}'
```

| Optional field | Meaning |
|---|---|
| `item_limit` | How many items to collect. The default is 20 and the most is `MAX_ITEMS_PER_JOB`. |
| `shape` | A sample of the data you want, such as `{"title": "x", "price": 1.5}`. The values only show the type. Without it, common product fields are collected. A list of objects becomes its own Excel sheet. |
| `alternative_url` | An address to use when the first one fails. |
| `allow_alternative` | Use a saved source for that site when the first address fails. |

`examples/mens-wear.json` is a full request with a custom shape. It collects 250 men's items with their size tables:

```bash
curl -X POST http://localhost:8080/api/v1/jobs -H 'Content-Type: application/json' -d @examples/mens-wear.json
```

Open `/api/v1/jobs/{id}/export?format=xlsx` with the returned ID when the job is completed. The workbook has these sheets:

| Sheet | One row is |
|---|---|
| `Items` | one product |
| `size_chart` | one measurement of one size, in size order |
| `reviews` | one review |
| `Sources` | where the data came from |
| `Report` | how many items have each field, and the pages that failed |

`item_no` and the product number connect the sheets.

## Alternative sources

A site can refuse crawlers on its list page or on its item pages. Both are checked before the crawl starts. The job then has `blocked: true` and a `block_reason` at once, and these are tried in order:

1. The `alternative_url` of the request.
2. With `allow_alternative`, the sources saved in `internal/source/sites`: the official adidas store on Rakuten for adidas.jp, and a Rakuten Ichiba search for any other `.jp` site.

The same happens when the first address cannot be reached or has no items, with `blocked: false`. Without an alternative the job stops and says why. If a site starts to refuse in the middle of a crawl, the items collected so far are kept and the job ends as `partial`.

The job and the file always name the source that was used.

## Structure

```
cmd/api            starts the API and the background worker
cmd/migrate        database migrations
config             environment settings
entity             domain structs
infra/db           PostgreSQL connection
internal/job       job API, repository and queue
internal/shape     reads the requested data shape
internal/crawler   page requests, headless Chrome, robots.txt, pacing, link discovery
internal/extract   finds values and tables in a page
internal/source    site profiles and saved alternatives
internal/export    Excel and JSON files
internal/worker    runs the steps of a job
migrations         SQL files
examples           ready request bodies
```

## Add a site or an alternative source

Most sites need nothing. For a site that needs help, add a JSON file to `internal/source/sites`, as in `adidas-rakuten.json`, and restart the API. `fields` holds the CSS selector of each field. `alternatives` lists the pages to use when another domain refuses the crawler. No Go code changes.

## Limits

- The crawler does not go around bot protection. On a refusal it stops or uses an alternative source.
- Chrome identifies itself as `CrawlifyBot`, follows `robots.txt` and cannot open private network addresses.
- Check the terms of a site before you collect from it.

## Browser settings

`BROWSER_PATH` is only needed when Chrome is not found by itself. Keep `BROWSER_SANDBOX=true`. The Docker image includes Chromium, and `compose.yaml` turns off Docker's seccomp filter for the API because Chrome's own sandbox needs it.

## Deploy

On a server with Docker:

```bash
docker compose up -d --build
```

This starts PostgreSQL, applies the migrations and starts the API on `127.0.0.1:8080`. Put a reverse proxy with HTTPS in front, for example Caddy:

```
api.example.com {
    reverse_proxy 127.0.0.1:8080
}
app.example.com {
    reverse_proxy 127.0.0.1:3001
}
```

Set these in `.env`: `ENV=production`, `CORS_ALLOWED_ORIGINS=https://app.example.com`, `TRUST_PROXY=true`.
