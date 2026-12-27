# Crawlify: Web scraping app

Backend service written in Go that crawls men's wear product pages (target: 200–300 products) and exports the collected data to Excel (`.xlsx`) or JSON.

A Next.js frontend is also available on the `frontend` branch to view crawl progress and download exports via this API.

- **Frontend Demo:** [`https://YOUR-FRONTEND-DEMO-URL`](https://YOUR-FRONTEND-DEMO-URL) *(replace after deployment)*
- **Exported File:** [`products.xlsx`](./products.xlsx)

## Branches

| Branch | What it has |
| --- | --- |
| [`main`](https://github.com/Sabbir185/golang-web-crawler/tree/main) | Final Go API, crawler, and `products.xlsx` |
| [`feature/crawler`](https://github.com/Sabbir185/golang-web-crawler/tree/feature/crawler) | Go API and crawler |
| [`frontend`](https://github.com/Sabbir185/golang-web-crawler/tree/frontend) | Website, built with Next.js (`http://localhost:3001`) |

```bash
git clone https://github.com/Sabbir185/golang-web-crawler.git crawling
git clone -b frontend https://github.com/Sabbir185/golang-web-crawler.git crawling-web
```

Start the API first, then the website. See the `frontend` branch README for its setup commands.

## Architecture

![Crawlify Backend Architecture](./docs/architecture.png)

## Data Source Note

The target site (`https://www.adidas.jp/men-clothing`) blocks automated requests with **HTTP 403**, so data was collected from the official **adidas Rakuten store** (`https://item.rakuten.co.jp/adidas/c/0000024316/`).

- **Collected:** 250 products (`2` failed with HTTP 503: `ks4230`, `jz4704`)
- **Size chart:** 249 / 250 products (`6,839` rows, kept in size order)
- **Keywords:** joined with commas in a single column
- **Not present on the Rakuten store:** `size_fit` (sense of size), `coordinated_products`, `special_functions`, `recommended_rate`, `fit_rating`, `length_rating`, `quality_rating`, `comfort_rating`, `original_price`
- **Limited on the Rakuten store:** `rating` (2 / 250 products) and `reviews` (14 / 250 products, 18 rows)

### Sheets in `products.xlsx`

| Sheet | Rows | Description |
| --- | ---: | --- |
| `Items` | 250 | Product URL, breadcrumb, category, name, number, price, stock, sizes, images, description, features, keywords |
| `size_chart` | 6,839 | Ordered measurements per product and size |
| `reviews` | 18 | Review date, rating, title, text, reviewer ID |
| `Sources` | 1 | Requested URL, fallback source used, and 403 reason |
| `Report` | 33 | Field fill rates and failed page list |

## Run Locally

Needs Go 1.27, Docker, and Google Chrome.

```bash
cp .env.example .env
make db-up
make migrate-up
make run
```

Server starts on `http://localhost:8080`.

```bash
# Start the 250-item crawl
curl -X POST http://localhost:8080/api/v1/jobs \
  -H 'Content-Type: application/json' \
  -d @examples/mens-wear.json

# Check progress
curl http://localhost:8080/api/v1/jobs/JOB_ID

# Download Excel
curl -o products.xlsx "http://localhost:8080/api/v1/jobs/JOB_ID/export?format=xlsx"
```

## Run with Docker

```bash
cp .env.example .env
docker compose up -d --build
```
