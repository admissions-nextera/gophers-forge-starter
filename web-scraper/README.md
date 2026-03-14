# 🕷️ Project #2 — Concurrent Web Scraper

**Day 2 · 45 minutes · Goroutines + Channels in the wild**

Scrape multiple live websites in parallel, extract titles and word counts,
handle failures per-URL, and print a sorted timing report.

## What it does
```
🕷️  Gopher's Forge Web Scraper
Scraping 6 URLs concurrently...

  ✅   68ms   https://go.dev                  "The Go Programming Language"  (4,218 words)
  ✅   91ms   https://pkg.go.dev              "Go Packages"                  (1,832 words)
  ❌  502ms   https://this-does-not-exist.go  dial tcp: no such host

  ──────────────────────────────────────────────────
  Scraped:  5 / 6 URLs
  Total:    612ms
```

## Concepts practiced
- Goroutines (one per URL)
- Buffered channels for result collection
- sync.WaitGroup to wait for all goroutines
- Directional channels: chan<- ScrapeResult
- Per-URL error handling (one failure doesn't stop others)
- sort.Slice with an anonymous comparator

## How to start
```bash
cd skeleton
go run main.go
```

Follow the TODO comments — 9 steps from struct definition to full main().
