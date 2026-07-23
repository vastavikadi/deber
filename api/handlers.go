package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/vastavikadi/deber/config"
	"github.com/vastavikadi/deber/crawler"
	"github.com/vastavikadi/deber/embeddings"
	"github.com/vastavikadi/deber/index"
	"github.com/vastavikadi/deber/nlp"
	"github.com/vastavikadi/deber/ranking"
	"github.com/vastavikadi/deber/storage"
)

// Handlers holds all dependencies needed by the HTTP handlers.
type Handlers struct {
	cfg      *config.Config
	db       *storage.DB
	idx      *index.InvertedIndex
	embedder *embeddings.Embedder
	vstore   *embeddings.VectorStore
	ranker   *ranking.Ranker
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(
	cfg *config.Config,
	db *storage.DB,
	idx *index.InvertedIndex,
	embedder *embeddings.Embedder,
	vstore *embeddings.VectorStore,
	ranker *ranking.Ranker,
) *Handlers {
	return &Handlers{
		cfg:      cfg,
		db:       db,
		idx:      idx,
		embedder: embedder,
		vstore:   vstore,
		ranker:   ranker,
	}
}

// HandleSearch handles GET /api/search?q=...&page=1&limit=10
func (h *Handlers) HandleSearch(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	query := r.URL.Query().Get("q")
	if query == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "query parameter 'q' is required",
			Code:  400,
		})
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	ctx := r.Context()

	// NLP pipeline on the query
	queryTerms := nlp.Process(query)
	if len(queryTerms) == 0 {
		writeJSON(w, http.StatusOK, SearchResponse{
			Query:     query,
			TotalHits: 0,
			Page:      page,
			Limit:     limit,
			TimeTaken: time.Since(start).String(),
			Results:   []SearchResult{},
		})
		return
	}

	// Run TF-IDF search and semantic search in parallel
	var tfidfHits []index.SearchHit
	var semanticHits []embeddings.VectorResult
	var tfidfErr, semanticErr error

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		tfidfHits, tfidfErr = h.idx.Search(ctx, queryTerms)
	}()

	go func() {
		defer wg.Done()
		queryVec, err := h.embedder.EmbedQuery(ctx, query)
		if err != nil {
			semanticErr = err
			return
		}
		semanticHits, semanticErr = h.vstore.Search(ctx, h.cfg.QdrantCollection, queryVec, uint64(limit*3))
	}()

	wg.Wait()

	if tfidfErr != nil {
		log.Printf("[search] TF-IDF error: %v", tfidfErr)
	}
	if semanticErr != nil {
		log.Printf("[search] Semantic error: %v", semanticErr)
	}

	// Hybrid ranking (alpha=0.4 favors semantic slightly)
	ranked, err := h.ranker.Rank(ctx, queryTerms, tfidfHits, semanticHits, 0.4)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: fmt.Sprintf("ranking error: %v", err),
			Code:  500,
		})
		return
	}

	// Pagination
	totalHits := len(ranked)
	startIdx := (page - 1) * limit
	endIdx := startIdx + limit
	if startIdx > len(ranked) {
		startIdx = len(ranked)
	}
	if endIdx > len(ranked) {
		endIdx = len(ranked)
	}
	pageResults := ranked[startIdx:endIdx]

	// Convert to API response
	results := make([]SearchResult, len(pageResults))
	for i, r := range pageResults {
		results[i] = SearchResult{
			URL:           r.URL,
			Title:         r.Title,
			Description:   r.Description,
			Snippet:       r.Snippet,
			Score:         r.Score,
			TFIDFScore:    r.TFIDFScore,
			SemanticScore: r.SemanticScore,
			Language:      r.Language,
			LastCrawled:   r.LastCrawled,
		}
	}

	writeJSON(w, http.StatusOK, SearchResponse{
		Query:     query,
		TotalHits: totalHits,
		Page:      page,
		Limit:     limit,
		TimeTaken: time.Since(start).String(),
		Results:   results,
	})
}

// HandleCrawl handles POST /api/crawl
func (h *Handlers) HandleCrawl(w http.ResponseWriter, r *http.Request) {
	var req CrawlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid JSON body",
			Code:  400,
		})
		return
	}

	if req.SeedURL == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "seed_url is required",
			Code:  400,
		})
		return
	}
	if req.MaxPages <= 0 {
		req.MaxPages = h.cfg.CrawlMaxPages
	}
	if req.MaxDepth <= 0 {
		req.MaxDepth = h.cfg.CrawlMaxDepth
	}

	// Start the crawl in a background goroutine
	go func() {
		ctx := context.Background()
		cfg := crawler.CrawlConfig{
			SeedURL:     req.SeedURL,
			MaxWorkers:  h.cfg.CrawlMaxWorkers,
			MaxPages:    req.MaxPages,
			MaxDepth:    req.MaxDepth,
			SameDomain:  !req.CrossDomain,
			CrossDomain: req.CrossDomain,
			RatePerSec:  h.cfg.CrawlRatePerSec,
			BurstSize:   h.cfg.CrawlBurstSize,
			UserAgent:   h.cfg.CrawlUserAgent,
			Timeout:     h.cfg.CrawlTimeout,
		}

		ProcessCrawl(ctx, cfg, h.cfg, h.db, h.idx, h.embedder, h.vstore)
	}()

	writeJSON(w, http.StatusAccepted, CrawlResponse{
		Status:  "accepted",
		Message: fmt.Sprintf("Crawl started for %s (max %d pages, depth %d)", req.SeedURL, req.MaxPages, req.MaxDepth),
	})
}

// HandleHealth handles GET /api/health
func (h *Handlers) HandleHealth(w http.ResponseWriter, r *http.Request) {
	resp := HealthResponse{
		Status:   "ok",
		Database: "ok",
		Qdrant:   "ok",
	}

	// Check DB
	ctx := r.Context()
	if err := h.db.Pool.Ping(ctx); err != nil {
		resp.Status = "degraded"
		resp.Database = fmt.Sprintf("error: %v", err)
	}

	writeJSON(w, http.StatusOK, resp)
}

// HandleStats handles GET /api/stats
func (h *Handlers) HandleStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	totalPages, _ := h.db.GetTotalPages(ctx)

	var totalTerms int
	h.db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM doc_frequency").Scan(&totalTerms)

	var lastCrawled string
	var crawlTime time.Time
	err := h.db.Pool.QueryRow(ctx, "SELECT MAX(last_crawl_at) FROM pages").Scan(&crawlTime)
	if err == nil && !crawlTime.IsZero() {
		lastCrawled = crawlTime.Format("2006-01-02T15:04:05Z")
	}

	writeJSON(w, http.StatusOK, StatsResponse{
		TotalPages:  totalPages,
		TotalTerms:  totalTerms,
		LastCrawled: lastCrawled,
	})
}

// ProcessCrawl runs the full crawl → parse → index → embed pipeline.
// This is also used by the scheduler for re-crawling.
func ProcessCrawl(
	ctx context.Context,
	crawlCfg crawler.CrawlConfig,
	appCfg *config.Config,
	db *storage.DB,
	idx *index.InvertedIndex,
	embedder *embeddings.Embedder,
	vstore *embeddings.VectorStore,
) {
	results, err := crawler.Crawl(ctx, crawlCfg)
	if err != nil {
		log.Printf("[pipeline] Crawl failed: %v", err)
		return
	}

	var processed int
	for page := range results {
		// Check for duplicate content
		dedup, err := db.CheckDuplicate(ctx, page.ContentHash, page.URL)
		if err != nil {
			log.Printf("[pipeline] Dedup check error for %s: %v", page.URL, err)
		}
		if dedup != nil && dedup.IsDuplicate {
			log.Printf("[pipeline] Skipping duplicate %s (same content as %s)", page.URL, dedup.ExistingURL)
			continue
		}

		// Store page metadata
		pageID, err := db.UpsertPage(ctx, storage.PageInput{
			URL:          page.URL,
			CanonicalURL: page.CanonicalURL,
			Title:        page.Title,
			Description:  page.Description,
			Language:     page.Language,
			RawText:      page.RawText,
			WordCount:    page.WordCount,
			ContentHash:  page.ContentHash,
			Links:        page.Links,
			StatusCode:   page.StatusCode,
		})
		if err != nil {
			log.Printf("[pipeline] Upsert error for %s: %v", page.URL, err)
			continue
		}

		// Build inverted index
		tokens := nlp.Process(page.RawText)
		if err := idx.BuildIndex(ctx, pageID, tokens); err != nil {
			log.Printf("[pipeline] Index error for %s: %v", page.URL, err)
		}

		// Generate and store embeddings
		if len(page.Chunks) > 0 {
			chunkTexts := make([]string, len(page.Chunks))
			for i, c := range page.Chunks {
				chunkTexts[i] = c.Text
			}

			vectors, err := embedder.EmbedBatch(ctx, chunkTexts)
			if err != nil {
				log.Printf("[pipeline] Embedding error for %s: %v", page.URL, err)
			} else {
				vChunks := make([]embeddings.VectorChunk, len(vectors))
				for i, vec := range vectors {
					vChunks[i] = embeddings.VectorChunk{
						ID:        uint64(pageID*1000 + int64(i)),
						PageID:    pageID,
						URL:       page.URL,
						Title:     page.Title,
						ChunkText: page.Chunks[i].Text,
						Vector:    vec,
					}
				}

				if err := vstore.UpsertChunks(ctx, appCfg.QdrantCollection, vChunks); err != nil {
					log.Printf("[pipeline] Vector store error for %s: %v", page.URL, err)
				}
			}
		}

		processed++
		log.Printf("[pipeline] Indexed page %d: %s", pageID, page.URL)
	}

	log.Printf("[pipeline] Pipeline complete — %d pages processed", processed)
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
