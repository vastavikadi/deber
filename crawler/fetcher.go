package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Fetcher handles HTTP fetching with per-domain rate limiting.
type Fetcher struct {
	client    *http.Client
	userAgent string
	ratePerSec float64
	burstSize  int

	mu       sync.Mutex
	limiters map[string]*rate.Limiter
}

// NewFetcher creates a Fetcher with rate limiting and timeout.
func NewFetcher(userAgent string, timeout time.Duration, ratePerSec float64, burstSize int) *Fetcher {
	return &Fetcher{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		userAgent:  userAgent,
		ratePerSec: ratePerSec,
		burstSize:  burstSize,
		limiters:   make(map[string]*rate.Limiter),
	}
}

// getLimiter returns a per-domain rate limiter, creating one if needed.
func (f *Fetcher) getLimiter(domain string) *rate.Limiter {
	f.mu.Lock()
	defer f.mu.Unlock()

	if l, ok := f.limiters[domain]; ok {
		return l
	}
	l := rate.NewLimiter(rate.Limit(f.ratePerSec), f.burstSize)
	f.limiters[domain] = l
	return l
}

// Fetch downloads a URL with rate limiting and returns the result.
func (f *Fetcher) Fetch(ctx context.Context, url string, domain string) (*FetchResult, error) {
	// Wait for rate limiter
	limiter := f.getLimiter(domain)
	if err := limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter wait: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request for %s: %w", url, err)
	}

	req.Header.Set("User-Agent", f.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	// Only process HTML responses
	contentType := resp.Header.Get("Content-Type")

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body %s: %w", url, err)
	}

	return &FetchResult{
		URL:         url,
		StatusCode:  resp.StatusCode,
		Body:        body,
		ContentType: contentType,
		FetchedAt:   time.Now(),
	}, nil
}

// IsHTML checks if the content type is HTML.
func IsHTML(contentType string) bool {
	for _, ct := range []string{"text/html", "application/xhtml+xml"} {
		if len(contentType) >= len(ct) && contentType[:len(ct)] == ct {
			return true
		}
	}
	return false
}
