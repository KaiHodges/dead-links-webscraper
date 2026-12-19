# dead-links-webscraper

A concurrent web crawler in Go that finds dead links on a website. A link counts as dead if it
returns a 4xx/5xx status code or cannot be reached at all (DNS error, refused connection, timeout).

It crawls every page on the start URL's domain and also checks the external links it finds there
(without crawling those sites further).

## Usage

```bash
go build -o scraper/scraper ./scraper
./scraper/scraper https://example.com
```

Example output:

```
Crawling https://example.com ...
404  https://example.com/missing.html  (found on https://example.com/)
404  https://example.com/old.html  (found on https://example.com/blog)

Checked 7 links, 2 dead.
```

Only dead links are printed, sorted, together with the page each one was found on.

### JSON output

`--json` prints every link the crawler found, dead or not. The flag goes before the URL.

```bash
./scraper/scraper --json https://example.com
```

```json
[
  {
    "from": "https://example.com/",
    "to": "https://example.com/missing.html",
    "status": "404"
  }
]
```

`status` is the HTTP status code of `to`, or an error message if it could not be reached. A link that
appears on several pages is listed once per page.

### Demo site

`demo` serves a small made-up café website with a few dead links, so you can try the crawler locally:

```bash
go run ./demo                                  # serves http://localhost:8080
./scraper/scraper http://localhost:8080        # in another terminal
```

## How it works

```
               discovered            toFetch
 workers ───────────────▶ broker ───────────────▶ workers
    ▲                                                │
    └──────── new links found on internal pages ─────┘
```

* **Worker pool:** 16 goroutines take URLs from `toFetch`, fetch them and record the status.
  Internal HTML pages are parsed for new links. External links are only status-checked.
* **Broker:** A goroutine between `discovered` and `toFetch` buffers URLs in a slice that can
  grow as needed. Without it, workers sending to a full fixed-size channel could block each other
  and deadlock.
* **Termination:** A `sync.WaitGroup` counts URLs that are queued or being processed. A watcher
  goroutine waits for it to reach zero and then signals the broker to close `toFetch`, so the
  workers exit. This tells "the queue is empty for a moment" apart from "everything is done".
* **Deduplication:** A mutex-guarded map holds every URL seen. A worker claims a new URL by
  inserting it as `pending` under the lock, so each URL is fetched only once.
* **URL normalisation:** Links are cleaned before they are compared. Relative paths are resolved
  against the page, fragments are dropped, the host is lowercased, default ports are removed and
  trailing slashes are merged. Non-HTTP schemes (`mailto:`, `javascript:`, …) are skipped.
* **Robustness:** HTTP requests use a 10-second timeout. Only `2xx` responses with
  `Content-Type: text/html` are parsed for links.

## Project structure

```
demo/
  main.go                  Demo site to crawl
scraper/
  main.go                  Entry point, broker, watcher, worker pool and output (+ tests)
  internal/
    parser/                HTML parsing, link extraction and URL normalisation (+ tests)
    urlutil/               URL validation and internal/external classification
```

## Testing

```bash
go test ./...
```

`internal/parser/parser_test.go` has table-driven tests for URL normalisation: relative and
protocol-relative links, fragments, trailing slashes, host case, default ports and rejected
schemes. `scraper/main_test.go` crawls a local test server and checks the link graph.

## Limitations

* No rate limiting and no `robots.txt` support. Use it on sites you own or are allowed to crawl.
* No limit on the number of pages, so very large sites take a long time.
