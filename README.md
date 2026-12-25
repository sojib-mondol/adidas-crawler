# ADIDAS Japan Men's Product Crawler (Golang)

A Go web crawler built for the **Backend Engineer Tech Test (Crawling Test)** to acquire structured product details, garment size measurement tables, coordinated products, user reviews, ratings, special functions, and keywords from the Men's section of ADIDAS Japan (`https://shop.adidas.jp/men/` → `https://www.adidas.jp/men`) and export them to a normalized, multi-sheet Excel spreadsheet (`.xlsx`).

---

## Architecture & Approach

### 1. Site Redesign & API-Driven Crawling
- `https://shop.adidas.jp/men/` now permanently redirects (HTTP `301`) to `https://www.adidas.jp/men`, which runs on Adidas's Next.js ("Glass") storefront backed by first-party JSON APIs.
- Rather than brittle HTML/CSS scraping, this crawler uses **`chromedp`** (Go Chrome DevTools Protocol client) to establish a normal browser session on `https://www.adidas.jp/men` and query the official storefront JSON endpoints with rate limiting, exponential backoff retries, and atomic JSON checkpointing:
  - **PLP Listing:** `/api/plp/content-engine?query=メンズ-ウェア・服&start={offset}&sort=top-sellers` (with `/plp-app/api/taxonomy/...` fallback)
  - **Core Product Detail:** `/api/products/{productId}`
  - **Available Sizes & Stock:** `/api/products/{productId}/availability`
  - **Garment Size Table (`実寸サイズ`):** `/size-chart/api/size-chart/{size_chart_id}?locale=ja_JP&productId={productId}`
  - **Coordinated Products (Complete the Look):** `/gw/prd/recommendations/products/{productId}/ctl`
  - **Ratings & Sub-Ratings Summary:** `/api/models/{model_number}/ratings`
  - **Paginated User Reviews:** `/api/models/{model_number}/reviews?limit=10&offset={offset}`
  - **Special Functions (`搭載機能`):** `/content-service/api/metapages/pdp-story` + `attribute_list.technologies` / `functions`

### 2. Why Men's Clothing (`メンズ-ウェア・服`, 250 Products)
- The assessment highlights the **Size Table** (`Chest size`, `Back length`, and other measurements kept in size sequence) as the most important requirement, with a quantity of **200–300 products**.
- On `www.adidas.jp`, footwear returns `size-chart-NA`, whereas **Men's Clothing (`メンズ-ウェア・服`)** provides full product-specific garment measurement tables (`実寸サイズ`: `胸囲`, `うしろ着丈`, `袖丈`, `袖口幅`, `ウエスト`, `股下`, `股上`, `ヒップ`, `裾回り`, etc.). Crawling **250 Men's Clothing products** ensures comprehensive Size Table coverage within the 200–300 requirement.

### 3. Spreadsheet Design (`output/adidas_men_products.xlsx`)
Generated in pure Go via [`excelize`](https://github.com/qax-os/excelize) with frozen headers, auto-filters, styled headers, numeric/currency formatting, and clickable URLs across **6 relational sheets** linked by `Product ID`:

| Sheet | Granularity | Contents |
|---|---|---|
| `Summary` | Overview | Crawl metrics, workbook data dictionary, and technical notes on `shop.adidas.jp` → `www.adidas.jp` |
| `Products` | 1 row / product | URL, Breadcrumb, Category, Name, Pricing, Image URLs, Available Sizes, Sense of Size, Description (Title, General, Itemization), Size Table Summary, Special Functions, Rating Summary & Sub-Ratings (Fit, Length, Quality, Comfort), and **all Keywords (comma-separated in a single column)** |
| `Size_Tables` | 1 row / `(Product ID, Size Sequence)` | Preserves exact size sequence (`1, 2, 3...` for `J/XS, J/S, J/M, ...`) alongside dedicated measurement columns (`胸囲`, `うしろ着丈`, `袖丈`, `ウエスト`, `股下`, etc.) and an ordered measurement sequence column |
| `Coordinated_Products` | 1 row / CTL item | "Let's complete the coordination" items: Name, Pricing, Product Number, Image URL, Product Page URL |
| `Reviews` | 1 row / user review | Date, Rating, Review Title, Review Description, Reviewer ID, Recommended |
| `Special_Functions` | 1 row / function | Special function / technology name, description, and source |

---

## Project Structure

```text
adidas-crawler/
├── cmd/crawler/main.go            # CLI entrypoint & flags
├── internal/
│   ├── client/cdp_client.go       # ChromeDP session, batch fetch, rate limiting & retries
│   ├── crawler/
│   │   ├── api_types.go           # Adidas JP API response DTOs
│   │   ├── parser.go              # Pure JSON-to-domain transformation logic
│   │   ├── parser_test.go         # Unit tests for parsing & sequence preservation
│   │   └── crawler.go             # PLP discovery, PDP enrichment, pagination & checkpointing
│   ├── exporter/
│   │   ├── excel.go               # Multi-sheet .xlsx workbook generator
│   │   └── excel_test.go          # Unit tests for Excel structure & output validation
│   └── model/product.go           # Domain models
├── output/
│   ├── adidas_men_products.xlsx   # Generated Excel deliverable
│   └── products_cache.json        # Resumable JSON crawl snapshot
├── Makefile
├── go.mod
└── README.md
```

---

## Usage

### Prerequisites
- Go 1.22+ (developed with Go 1.27)
- Google Chrome / Chromium installed locally

### Run Unit Tests
```bash
go test -v ./...
```

### Run Live Crawl (250 Products)
Launch a managed Chrome instance automatically:
```bash
go run ./cmd/crawler -limit 250 -out output/adidas_men_products.xlsx
```

Or attach to an existing Chrome browser with remote debugging enabled (`chrome://inspect/#remote-debugging`):
```bash
go run ./cmd/crawler -cdp-url auto -limit 250 -out output/adidas_men_products.xlsx
```

### Re-export Excel from Cached JSON (No Network)
```bash
go run ./cmd/crawler -from-cache -cache output/products_cache.json -out output/adidas_men_products.xlsx
```

### CLI Flags
| Flag | Default | Description |
|---|---|---|
| `-query` | `メンズ-ウェア・服` | PLP taxonomy query (`メンズ-ウェア・服` or `メンズ`) |
| `-sort` | `top-sellers` | PLP sort order |
| `-limit` | `250` | Target product count (200–300) |
| `-max-reviews` | `50` | Maximum individual reviews per product (`0` = unlimited) |
| `-cdp-url` | `""` | Remote CDP endpoint (`auto`, `ws://...`, `http://...`, or empty to launch Chrome) |
| `-headless` | `true` | Run managed Chrome headless (ignored when `-cdp-url` is set) |
| `-delay-ms` | `180` | Minimum polite delay (ms) between request batches |
| `-cache` | `output/products_cache.json` | Checkpoint & resume JSON file |
| `-out` | `output/adidas_men_products.xlsx` | Output Excel file path |
| `-from-cache` | `false` | Export directly from `-cache` without live crawling |
