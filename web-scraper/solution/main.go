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

type ScrapeResult struct {
	URL       string
	Title     string
	WordCount int
	Duration  time.Duration
	Err       error
}

var targets = []string{
	"https://go.dev",
	"https://pkg.go.dev",
	"https://blog.golang.org",
	"https://gobyexample.com",
	"https://this-does-not-exist.go",
	"https://github.com/golang/go",
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

var titleRegex = regexp.MustCompile(`(?i)<title[^>]*>([^<]+)</title>`)

func extractTitle(html string) string {
	matches := titleRegex.FindStringSubmatch(html)
	if len(matches) < 2 {
		return "(no title)"
	}
	title := strings.TrimSpace(matches[1])
	if len(title) > 50 {
		title = title[:47] + "..."
	}
	return title
}

func countWords(html string) int {
	tagRegex := regexp.MustCompile(`<[^>]+>`)
	text := tagRegex.ReplaceAllString(html, " ")
	return len(strings.Fields(text))
}

func scrapeURL(url string, results chan<- ScrapeResult, wg *sync.WaitGroup) {
	defer wg.Done()
	start := time.Now()

	resp, err := httpClient.Get(url)
	if err != nil {
		results <- ScrapeResult{URL: url, Err: err, Duration: time.Since(start)}
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		results <- ScrapeResult{URL: url, Err: err, Duration: time.Since(start)}
		return
	}

	html := string(body)
	results <- ScrapeResult{
		URL:       url,
		Title:     extractTitle(html),
		WordCount: countWords(html),
		Duration:  time.Since(start),
		Err:       nil,
	}
}

func printReport(results []ScrapeResult, total time.Duration) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].Duration < results[j].Duration
	})

	fmt.Println()
	success, failed := 0, 0

	for _, r := range results {
		if r.Err != nil {
			failed++
			fmt.Printf("  ❌ %4dms   %-45s %s\n",
				r.Duration.Milliseconds(), r.URL, r.Err.Error())
		} else {
			success++
			fmt.Printf("  ✅ %4dms   %-45s %-35q (%d words)\n",
				r.Duration.Milliseconds(), r.URL, r.Title, r.WordCount)
		}
	}

	fmt.Printf("\n  %s\n", strings.Repeat("─", 50))
	fmt.Printf("  Scraped:  %d / %d URLs\n", success, len(results))
	fmt.Printf("  Failed:   %d / %d URLs\n", failed, len(results))
	fmt.Printf("  Total:    %dms\n", total.Milliseconds())
}

func main() {
	fmt.Println("🕷️  Gopher's Forge Web Scraper")
	fmt.Printf("Scraping %d URLs concurrently...\n", len(targets))

	results := make(chan ScrapeResult, len(targets))
	var wg sync.WaitGroup
	start := time.Now()

	for _, url := range targets {
		wg.Add(1)
		go scrapeURL(url, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var allResults []ScrapeResult
	for r := range results {
		allResults = append(allResults, r)
	}

	printReport(allResults, time.Since(start))
}
