package crawler

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RobotsChecker caches and checks robots.txt rules per domain.
type RobotsChecker struct {
	mu    sync.RWMutex
	cache map[string]*robotsRules
	ua    string
}

type robotsRules struct {
	disallowed  []string
	sitemapURLs []string
	crawlDelay  time.Duration
	fetchedAt   time.Time
}

// NewRobotsChecker creates a checker with the given user-agent for matching.
func NewRobotsChecker(userAgent string) *RobotsChecker {
	return &RobotsChecker{
		cache: make(map[string]*robotsRules),
		ua:    userAgent,
	}
}

// IsAllowed checks if a given path is allowed to be crawled for the domain.
func (rc *RobotsChecker) IsAllowed(domain, path string) bool {
	rules := rc.getRules(domain)
	if rules == nil {
		return true // If we can't fetch robots.txt, assume allowed
	}

	for _, disallowed := range rules.disallowed {
		if strings.HasPrefix(path, disallowed) {
			return false
		}
	}
	return true
}

// GetCrawlDelay returns the crawl delay specified in robots.txt, or 0.
func (rc *RobotsChecker) GetCrawlDelay(domain string) time.Duration {
	rules := rc.getRules(domain)
	if rules == nil {
		return 0
	}
	return rules.crawlDelay
}

// getRules fetches and caches robots.txt rules for a domain.
func (rc *RobotsChecker) getRules(domain string) *robotsRules {
	rc.mu.RLock()
	if rules, ok := rc.cache[domain]; ok {
		rc.mu.RUnlock()
		return rules
	}
	rc.mu.RUnlock()

	// Fetch robots.txt
	rules := rc.fetchRobots(domain)

	rc.mu.Lock()
	rc.cache[domain] = rules
	rc.mu.Unlock()

	return rules
}

// fetchRobots downloads and parses robots.txt for a domain.
func (rc *RobotsChecker) fetchRobots(domain string) *robotsRules {
	url := fmt.Sprintf("https://%s/robots.txt", domain)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		// Try HTTP fallback
		url = fmt.Sprintf("http://%s/robots.txt", domain)
		resp, err = client.Get(url)
		if err != nil {
			return nil
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	return parseRobotsTxt(string(body), rc.ua)
}

// parseRobotsTxt parses a robots.txt file and extracts rules for the user-agent.
func parseRobotsTxt(content, userAgent string) *robotsRules {
	rules := &robotsRules{fetchedAt: time.Now()}

	lines := strings.Split(content, "\n")
	var currentAgent string
	matchAll := false
	matchSpecific := false

	// Normalize the user agent for comparison
	uaLower := strings.ToLower(userAgent)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Remove comments
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}

		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(strings.ToLower(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch key {
		case "user-agent":
			agentLower := strings.ToLower(value)
			currentAgent = agentLower
			if agentLower == "*" {
				matchAll = true
			}
			if strings.Contains(uaLower, agentLower) {
				matchSpecific = true
			}

		case "disallow":
			if value == "" {
				continue
			}
			// Apply if matching user-agent or wildcard
			if matchSpecific || (matchAll && currentAgent == "*") {
				rules.disallowed = append(rules.disallowed, value)
			}

		case "crawl-delay":
			if matchSpecific || matchAll {
				var delay float64
				if _, err := fmt.Sscanf(value, "%f", &delay); err == nil {
					rules.crawlDelay = time.Duration(delay * float64(time.Second))
				}
			}

		case "sitemap":
			// Sitemap directives are global and are NOT scoped to User-agent.
			rules.sitemapURLs = append(rules.sitemapURLs, value)
		}
	}

	return rules
}

// GetSitemapURLs extracts all sitemap URLs from the robots.txt content for a domain.
func (rc *RobotsChecker) GetSitemapURLs(domain string) []string {
	rules := rc.getRules(domain)
	if rules == nil {
		return nil
	}

	urls := make([]string, len(rules.sitemapURLs))
	copy(urls, rules.sitemapURLs)

	return urls
}
