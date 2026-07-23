package crawler

import (
	"time"
)

// CrawlConfig holds all configuration for a crawl job.
type CrawlConfig struct {
	SeedURL      string
	MaxWorkers   int
	MaxPages     int
	MaxDepth     int
	SameDomain   bool
	CrossDomain  bool
	RatePerSec   float64
	BurstSize    int
	UserAgent    string
	Timeout      time.Duration
}

// PageResult is the output of crawling and parsing a single page.
type PageResult struct {
	URL          string
	CanonicalURL string
	Title        string
	Description  string
	Language     string
	RawText      string
	Links        []string
	Chunks       []Chunk
	ContentHash  string
	FetchedAt    time.Time
	StatusCode   int
	WordCount    int
}

// Chunk represents a text chunk extracted from a page with context.
type Chunk struct {
	URL         string
	PageTitle   string
	HeadingPath []string
	Text        string
	Words       int
	NodePath    string
}

// CrawlTask represents a single URL to be crawled.
type CrawlTask struct {
	URL       string
	Depth     int
	ParentURL string
}

// FetchResult holds the raw HTTP response data.
type FetchResult struct {
	URL         string
	StatusCode  int
	Body        []byte
	ContentType string
	FetchedAt   time.Time
}
