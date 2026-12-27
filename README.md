# Crawlify

Go backend service that crawls men's wear product pages (target: 200–300 products) and exports the data to Excel (`.xlsx`) or JSON.

- **Exported Data:** [`products.xlsx`](./products.xlsx) (250 products)
- **Frontend Demo:** [`https://YOUR-FRONTEND-DEMO-URL`](https://YOUR-FRONTEND-DEMO-URL) *(replace after deployment)*

## Branches

| Branch | What it has |
| --- | --- |
| [`main`](https://github.com/Sabbir185/golang-web-crawler/tree/main) | Final Go API, crawler, and `products.xlsx` |
| [`frontend`](https://github.com/Sabbir185/golang-web-crawler/tree/frontend) | Next.js website to view progress and download exports (`http://localhost:3001`) |

```bash
git clone https://github.com/Sabbir185/golang-web-crawler.git crawling
git clone -b frontend https://github.com/Sabbir185/golang-web-crawler.git crawling-web
```

Start the API first, then the website. See the `frontend` branch README for its run commands.

## Architecture

![Crawlify Backend Architecture](./docs/architecture.png)

## Data Source Note

`https://www.adidas.jp/men-clothing` blocks automated access (**HTTP 403**), so data was collected from the official **adidas Rakuten store** (`https://item.rakuten.co.jp/adidas/c/0000024316/`).

- **Collected:** 250 products (`2` failed with HTTP 503: `ks4230`, `jz4704`)
- **Size chart:** 249 / 250 products (`6,839` rows, kept in size order)
- **Keywords:** comma-separated in a single column
- **Missing on Rakuten:** `size_fit` (sense of size), `coordinated_products`, `special_functions`, `recommended_rate`, `fit_rating`, `length_rating`, `quality_rating`, `comfort_rating`, `original_price`
- **Limited on Rakuten:** `rating` (2 / 250) and `reviews` (14 / 250, 18 rows)

| Sheet in `products.xlsx` | Rows | Contents |
| --- | ---: | --- |
| `Items` | 250 | URL, breadcrumb, category, name, number, price, stock, sizes, images, description, features, keywords |
| `size_chart` | 6,839 | Ordered measurements per product and size |
| `reviews` | 18 | Date, rating, title, text, reviewer ID |
| `Sources` | 1 | Requested URL, fallback source used, and 403 reason |
| `Report` | 33 | Field fill rates and failed pages |

## Run

Needs **Go 1.27**, **Docker**, and **Google Chrome**.

```bash
cp .env.example .env
make db-up
make migrate-up
make run
```

Runs on `http://localhost:8080`. Or with Docker Compose:

```bash
cp .env.example .env
docker compose up -d --build
```

## API Usage

```bash
# Start crawl
curl -X POST http://localhost:8080/api/v1/jobs \
  -H 'Content-Type: application/json' \
  -d @examples/mens-wear.json

# Check progress
curl http://localhost:8080/api/v1/jobs/JOB_ID

# Download Excel
curl -o products.xlsx "http://localhost:8080/api/v1/jobs/JOB_ID/export?format=xlsx"
```
