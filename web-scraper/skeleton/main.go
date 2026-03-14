package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ─────────────────────────────────────────
// STEP 1 — ScrapeResult struct
// Holds everything we learn about one URL:
// URL, Title, WordCount, Duration, Err.
// ─────────────────────────────────────────
type ScrapeResult struct {
	// TODO: add fields
	// URL       string
	// Title     string
	// WordCount int
	// Duration  time.Duration
	// Err       error
}

// ─────────────────────────────────────────
// STEP 2 — targets
// Add 5-6 real URLs to scrape.
// Include one intentionally broken URL
// to test your error handling.
// ─────────────────────────────────────────
var targets = []string{
	// TODO: add URLs here
	// "https://go.dev",
	// "https://pkg.go.dev",
	// "https://this-does-not-exist.go",  ← intentional failure
}

// ─────────────────────────────────────────
// STEP 3 — HTTP client with timeout
// Create a package-level *http.Client with
// a 10-second timeout. Never use the default
// client — it has no timeout.
// ─────────────────────────────────────────
var httpClient = &http.Client{
	// TODO: set Timeout to 10 * time.Second
}

// ─────────────────────────────────────────
// STEP 4 — titleRegex
// A compiled regexp that matches the content
// of an HTML <title> tag.
// Pattern: (?i)<title[^>]*>([^<]+)</title>
// ─────────────────────────────────────────
var titleRegex = regexp.MustCompile(``) // TODO: fill in the pattern

// ─────────────────────────────────────────
// STEP 5 — extractTitle(html string) string
// Use titleRegex to find the title.
// Return "(no title)" if not found.
// Trim whitespace. Truncate to 50 chars.
// ─────────────────────────────────────────
func extractTitle(html string) string {
	// TODO
	return "(no title)"
}

// ─────────────────────────────────────────
// STEP 6 — countWords(html string) int
// Strip HTML tags with a regex, then use
// strings.Fields to count whitespace-delimited
// tokens in the remaining text.
// ─────────────────────────────────────────
func countWords(html string) int {
	// TODO
	return 0
}

// ─────────────────────────────────────────
// STEP 7 — scrapeURL
// This is the goroutine worker.
// - defer wg.Done() FIRST
// - record start time
// - make the HTTP GET request
// - on error: send failure ScrapeResult and return
// - defer resp.Body.Close()
// - read the body with io.ReadAll
// - send a success ScrapeResult
//
// Signature: func scrapeURL(url string, results chan<- ScrapeResult, wg *sync.WaitGroup)
// ─────────────────────────────────────────
func scrapeURL(url string, results chan<- ScrapeResult, wg *sync.WaitGroup) {
	// TODO
	_ = io.ReadAll // prevents unused import error
}

// ─────────────────────────────────────────
// STEP 8 — printReport
// Sort results by Duration (fastest first).
// Print ✅ for successes, ❌ for failures.
// Print a summary: scraped X/Y, total time.
// ─────────────────────────────────────────
func printReport(results []ScrapeResult, total time.Duration) {
	// TODO: sort using sort.Slice
	// TODO: loop and print each result
	// TODO: print summary line
	_ = sort.Slice // prevents unused import error
	_ = strings.Repeat
}

// ─────────────────────────────────────────
// STEP 9 — main
// 1. Print banner
// 2. Make a buffered channel: len(targets) capacity
// 3. Create a sync.WaitGroup
// 4. Record start time
// 5. Fan-out: for each url, wg.Add(1) then go scrapeURL(...)
// 6. In a separate goroutine: wg.Wait() then close(results)
// 7. Collect results: for r := range results { ... }
// 8. Call printReport
// ─────────────────────────────────────────
func main() {
	fmt.Println("🕷️  Gopher's Forge Web Scraper")
	fmt.Printf("Scraping %d URLs concurrently...\n", len(targets))

	// TODO: implement steps 2-8
	var _ sync.WaitGroup // prevents unused import error
}
