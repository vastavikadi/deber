package api

// SearchRequest represents a search query from the user.
type SearchRequest struct {
	Query string `json:"q"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

// SearchResponse is the JSON response returned by the search endpoint.
type SearchResponse struct {
	Query     string         `json:"query"`
	TotalHits int            `json:"total_hits"`
	Page      int            `json:"page"`
	Limit     int            `json:"limit"`
	TimeTaken string         `json:"time_taken"`
	Results   []SearchResult `json:"results"`
}

// SearchResult is a single result entry in the search response.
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

// CrawlRequest is the JSON body for triggering a crawl job.
type CrawlRequest struct {
	SeedURL      string `json:"seed_url"`
	MaxPages     int    `json:"max_pages"`
	MaxDepth     int    `json:"max_depth"`
	CrossDomain  bool   `json:"cross_domain"`
}

// CrawlResponse is returned after starting a crawl job.
type CrawlResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// StatsResponse is returned by the stats endpoint.
type StatsResponse struct {
	TotalPages  int    `json:"total_pages"`
	TotalTerms  int    `json:"total_terms"`
	LastCrawled string `json:"last_crawled"`
}

// HealthResponse is returned by the health endpoint.
type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Qdrant   string `json:"qdrant"`
}

// ErrorResponse is returned on errors.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
}
