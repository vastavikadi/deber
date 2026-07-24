package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// APIClient communicates with the Deber search engine API.
type APIClient struct {
	baseURL string
	client  *http.Client
}

// NewAPIClient creates a new API client for the given server URL.
func NewAPIClient(serverURL string) *APIClient {
	return &APIClient{
		baseURL: strings.TrimRight(serverURL, "/"),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Response Types

// SearchResponse mirrors the API's search response JSON.
type SearchResponse struct {
	Query     string         `json:"query"`
	TotalHits int            `json:"total_hits"`
	Page      int            `json:"page"`
	Limit     int            `json:"limit"`
	TimeTaken string         `json:"time_taken"`
	Results   []SearchResult `json:"results"`
}

// SearchResult is a single search result.
type SearchResult struct {
	URL           string  `json:"url"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Snippet       string  `json:"snippet"`
	Score         float64 `json:"score"`
	SparseScore   float64 `json:"sparse_score"`
	SemanticScore float64 `json:"semantic_score"`
	PageRank      float64 `json:"pagerank"`
	Language      string  `json:"language"`
	LastCrawled   string  `json:"last_crawled"`
}

// HealthResponse mirrors the API's health response.
type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Qdrant   string `json:"qdrant"`
}

// StatsResponse mirrors the API's stats response.
type StatsResponse struct {
	TotalPages  int    `json:"total_pages"`
	TotalTerms  int    `json:"total_terms"`
	LastCrawled string `json:"last_crawled"`
}

// CrawlResponse mirrors the API's crawl response.
type CrawlResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// ErrorResponse is an API error.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

// API Methods

// Search performs a search query against the Deber API.
func (c *APIClient) Search(query string, page, limit int) (*SearchResponse, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("limit", fmt.Sprintf("%d", limit))

	endpoint := fmt.Sprintf("%s/api/search?%s", c.baseURL, params.Encode())

	resp, err := c.client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err == nil {
			return nil, fmt.Errorf("API error (%d): %s", errResp.Code, errResp.Error)
		}
		return nil, fmt.Errorf("API error: HTTP %d", resp.StatusCode)
	}

	var result SearchResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &result, nil
}

// Health checks the API health endpoint.
func (c *APIClient) Health() (*HealthResponse, error) {
	endpoint := fmt.Sprintf("%s/api/health", c.baseURL)

	resp, err := c.client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	var result HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("parse health response: %w", err)
	}
	return &result, nil
}

// Stats retrieves index statistics.
func (c *APIClient) Stats() (*StatsResponse, error) {
	endpoint := fmt.Sprintf("%s/api/stats", c.baseURL)

	resp, err := c.client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("stats request failed: %w", err)
	}
	defer resp.Body.Close()

	var result StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("parse stats response: %w", err)
	}
	return &result, nil
}

// Crawl triggers a crawl job.
func (c *APIClient) Crawl(seedURL string, maxPages, maxDepth int) (*CrawlResponse, error) {
	payload := fmt.Sprintf(`{"seed_url":"%s","max_pages":%d,"max_depth":%d}`,
		seedURL, maxPages, maxDepth)

	endpoint := fmt.Sprintf("%s/api/crawl", c.baseURL)
	resp, err := c.client.Post(endpoint, "application/json", strings.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("crawl request failed: %w", err)
	}
	defer resp.Body.Close()

	var result CrawlResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("parse crawl response: %w", err)
	}
	return &result, nil
}

// SetBaseURL updates the server URL.
func (c *APIClient) SetBaseURL(serverURL string) {
	c.baseURL = strings.TrimRight(serverURL, "/")
}
