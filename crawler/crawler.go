package crawler

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
)

// Crawl starts a distributed crawl from the seed URL using a worker pool.
// It returns a channel of PageResults that are emitted as pages are crawled.
func Crawl(ctx context.Context, cfg CrawlConfig) (<-chan PageResult, error) {
	seedURL, err := url.Parse(cfg.SeedURL)
	if err != nil {
		return nil, fmt.Errorf("invalid seed URL %s: %w", cfg.SeedURL, err)
	}

	// Normalize the seed URL
	seedDomain := seedURL.Host

	// Create components
	frontier := NewFrontier(cfg.MaxPages * 2)
	fetcher := NewFetcher(cfg.UserAgent, cfg.Timeout, cfg.RatePerSec, cfg.BurstSize)
	robots := NewRobotsChecker(cfg.UserAgent)

	results := make(chan PageResult, cfg.MaxWorkers*2)
	var pageCount atomic.Int64
	var wg sync.WaitGroup
	var activeTasks sync.WaitGroup

	// Seed the frontier
	activeTasks.Add(1)
	frontier.Push(CrawlTask{
		URL:   cfg.SeedURL,
		Depth: 0,
	})

	// Launch worker pool
	for i := 0; i < cfg.MaxWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(ctx, workerID, cfg, seedDomain, frontier, fetcher, robots, results, &pageCount, &activeTasks)
		}(i)
	}

	// Close frontier when all tasks are complete
	go func() {
		activeTasks.Wait()
		frontier.Close()
	}()

	// Close results channel when all workers are done
	go func() {
		wg.Wait()
		close(results)
		log.Printf("[crawler] Crawl complete — %d pages processed", pageCount.Load())
	}()

	return results, nil
}

// worker is a single crawler goroutine that pulls tasks from the frontier.
func worker(
	ctx context.Context,
	id int,
	cfg CrawlConfig,
	seedDomain string,
	frontier *Frontier,
	fetcher *Fetcher,
	robots *RobotsChecker,
	results chan<- PageResult,
	pageCount *atomic.Int64,
	activeTasks *sync.WaitGroup,
) {
	for {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Check page limit
		if pageCount.Load() >= int64(cfg.MaxPages) {
			return
		}

		// Pop next task from frontier
		task, ok := frontier.Pop()
		if !ok {
			return // Frontier is closed
		}

		// Wrap processing in a closure to ensure Done() is called for the task
		func() {
			defer activeTasks.Done()

			// Parse the URL for domain checking
			parsed, err := url.Parse(task.URL)
			if err != nil {
				log.Printf("[worker-%d] Skip invalid URL: %s", id, task.URL)
				return
			}

			// Domain filter
			if cfg.SameDomain && !cfg.CrossDomain {
				if parsed.Host != seedDomain {
					return
				}
			}

			// Depth check
			if task.Depth > cfg.MaxDepth {
				return
			}

			// robots.txt check
			if !robots.IsAllowed(parsed.Host, parsed.Path) {
				log.Printf("[worker-%d] Blocked by robots.txt: %s", id, task.URL)
				return
			}

			// Fetch the page
			fetchResult, err := fetcher.Fetch(ctx, task.URL, parsed.Host)
			if err != nil {
				log.Printf("[worker-%d] Fetch error %s: %v", id, task.URL, err)
				return
			}

			// Only process HTML responses
			if fetchResult.StatusCode < 200 || fetchResult.StatusCode >= 300 {
				log.Printf("[worker-%d] Non-2xx status %d for %s", id, fetchResult.StatusCode, task.URL)
				return
			}
			if !IsHTML(fetchResult.ContentType) {
				return
			}

			// Parse the HTML
			pageResult, err := Parse(task.URL, fetchResult.Body)
			if err != nil {
				log.Printf("[worker-%d] Parse error %s: %v", id, task.URL, err)
				return
			}

			pageResult.FetchedAt = fetchResult.FetchedAt
			pageResult.StatusCode = fetchResult.StatusCode

			// Increment counter and check limit
			newCount := pageCount.Add(1)
			if newCount > int64(cfg.MaxPages) {
				return
			}

			log.Printf("[worker-%d] Crawled (%d/%d): %s — %q",
				id, newCount, cfg.MaxPages, task.URL, pageResult.Title)

			// Send result
			select {
			case results <- *pageResult:
			case <-ctx.Done():
				return
			}

			// Enqueue discovered links
			for _, link := range pageResult.Links {
				if pageCount.Load() >= int64(cfg.MaxPages) {
					break
				}

				// Domain filter for discovered links
				linkParsed, err := url.Parse(link)
				if err != nil {
					continue
				}

				if cfg.SameDomain && !cfg.CrossDomain {
					if linkParsed.Host != seedDomain {
						continue
					}
				}

				// Skip non-web schemes
				if linkParsed.Scheme != "http" && linkParsed.Scheme != "https" {
					continue
				}

				// Skip common non-page extensions
				if isNonPageURL(link) {
					continue
				}

				if frontier.Push(CrawlTask{
					URL:       link,
					Depth:     task.Depth + 1,
					ParentURL: task.URL,
				}) {
					activeTasks.Add(1)
				}
			}
		}()
	}
}

// isNonPageURL returns true for URLs pointing to non-HTML resources.
func isNonPageURL(u string) bool {
	lower := strings.ToLower(u)
	nonPageExts := []string{
		".pdf", ".jpg", ".jpeg", ".png", ".gif", ".svg", ".ico",
		".css", ".js", ".xml", ".json", ".zip", ".tar", ".gz",
		".mp3", ".mp4", ".avi", ".mov", ".webm", ".woff", ".woff2",
		".ttf", ".eot", ".doc", ".docx", ".xls", ".xlsx", ".ppt",
	}
	for _, ext := range nonPageExts {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}
