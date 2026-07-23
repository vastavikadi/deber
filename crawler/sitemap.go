package crawler

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// SitemapEntry represents a single URL entry from a sitemap.xml.
type SitemapEntry struct {
	URL      string    `xml:"loc"`
	LastMod  string    `xml:"lastmod"`
	Priority float64   `xml:"priority"`
	ParsedAt time.Time // when we parsed the sitemap
}

// sitemapIndex represents a sitemap index file that references other sitemaps.
type sitemapIndex struct {
	XMLName  xml.Name       `xml:"sitemapindex"`
	Sitemaps []sitemapEntry `xml:"sitemap"`
}

type sitemapEntry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod"`
}

// urlSet represents a standard sitemap with URL entries.
type urlSet struct {
	XMLName xml.Name       `xml:"urlset"`
	URLs    []SitemapEntry `xml:"url"`
}

// FetchSitemap downloads and parses a sitemap.xml file.
// It handles both <urlset> (direct URL list) and <sitemapindex> (nested sitemaps).
func FetchSitemap(ctx context.Context, sitemapURL string) ([]SitemapEntry, error) {
	body, err := fetchXML(ctx, sitemapURL)
	if err != nil {
		return nil, fmt.Errorf("fetch sitemap %s: %w", sitemapURL, err)
	}

	// Try parsing as a sitemap index first
	var idx sitemapIndex
	if err := xml.Unmarshal(body, &idx); err == nil && len(idx.Sitemaps) > 0 {
		log.Printf("[sitemap] Found sitemap index with %d sub-sitemaps at %s", len(idx.Sitemaps), sitemapURL)
		var allEntries []SitemapEntry
		for _, sm := range idx.Sitemaps {
			entries, err := FetchSitemap(ctx, sm.Loc)
			if err != nil {
				log.Printf("[sitemap] Error fetching sub-sitemap %s: %v", sm.Loc, err)
				continue
			}
			allEntries = append(allEntries, entries...)
		}
		return allEntries, nil
	}

	// Try parsing as a URL set
	var us urlSet
	if err := xml.Unmarshal(body, &us); err == nil && len(us.URLs) > 0 {
		now := time.Now()
		for i := range us.URLs {
			us.URLs[i].ParsedAt = now
			if us.URLs[i].Priority == 0 {
				us.URLs[i].Priority = 0.5 // default priority
			}
		}
		log.Printf("[sitemap] Parsed %d URLs from %s", len(us.URLs), sitemapURL)
		return us.URLs, nil
	}

	return nil, fmt.Errorf("no valid sitemap content found at %s", sitemapURL)
}

// DiscoverSitemapURLs tries to find sitemap URLs for a domain.
// It checks robots.txt Sitemap directives first, then falls back to /sitemap.xml.
func DiscoverSitemapURLs(robots *RobotsChecker, domain string) []string {
	// Check robots.txt for Sitemap directives
	sitemapURLs := robots.GetSitemapURLs(domain)
	if len(sitemapURLs) > 0 {
		return sitemapURLs
	}

	// Fallback: try standard sitemap.xml locations
	return []string{
		fmt.Sprintf("https://%s/sitemap.xml", domain),
	}
}

// SeedFromSitemaps fetches sitemaps and returns crawl tasks sorted by priority.
func SeedFromSitemaps(ctx context.Context, robots *RobotsChecker, domain string) []CrawlTask {
	sitemapURLs := DiscoverSitemapURLs(robots, domain)

	var tasks []CrawlTask
	seen := make(map[string]struct{})

	for _, sitemapURL := range sitemapURLs {
		entries, err := FetchSitemap(ctx, sitemapURL)
		if err != nil {
			log.Printf("[sitemap] %v", err)
			continue
		}

		for _, entry := range entries {
			u := strings.TrimRight(entry.URL, "/")
			if _, ok := seen[u]; ok {
				continue
			}
			seen[u] = struct{}{}

			tasks = append(tasks, CrawlTask{
				URL:   entry.URL,
				Depth: 0,
			})
		}
	}

	log.Printf("[sitemap] Discovered %d unique URLs from sitemaps for %s", len(tasks), domain)
	return tasks
}

// fetchXML downloads a URL and returns the response body.
func fetchXML(ctx context.Context, url string) ([]byte, error) {
	client := &http.Client{Timeout: 15 * time.Second}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "DeberBot/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	return body, nil
}
