package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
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

// HandleSearch handles GET /api/search?q=...&page=1&limit=10&alpha=0.35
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

	// Parse the query with the query language parser
	parsed := nlp.ParseQuery(query)
	allTerms := parsed.AllTerms()

	if len(allTerms) == 0 && !parsed.HasPhrases() {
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

	// Run BM25 search and semantic search in parallel
	var sparseHits []index.SearchHit
	var semanticHits []embeddings.VectorResult
	var sparseErr, semanticErr error

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		if parsed.HasPhrases() {
			// Use phrase search for the first phrase, term search for the rest
			for _, phrase := range parsed.Phrases {
				phraseHits, err := h.idx.PhraseSearch(ctx, phrase)
				if err != nil {
					sparseErr = err
					return
				}
				sparseHits = append(sparseHits, phraseHits...)
			}
			// Also search for regular terms
			if len(parsed.Terms) > 0 {
				termHits, err := h.idx.Search(ctx, parsed.Terms)
				if err != nil {
					sparseErr = err
					return
				}
				sparseHits = append(sparseHits, termHits...)
			}
		} else {
			sparseHits, sparseErr = h.idx.Search(ctx, allTerms)
		}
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

	if sparseErr != nil {
		log.Printf("[search] BM25 error: %v", sparseErr)
	}
	if semanticErr != nil {
		log.Printf("[search] Semantic error: %v", semanticErr)
	}

	// Determine ranking parameters
	params := h.ranker.AdaptiveParams(allTerms)

	// Per-request alpha override
	if alphaStr := r.URL.Query().Get("alpha"); alphaStr != "" {
		if a, err := strconv.ParseFloat(alphaStr, 64); err == nil {
			params.Alpha = a
			params.Beta = 1.0 - a - params.Gamma
			if params.Beta < 0 {
				params.Beta = 0
			}
		}
	}

	ranked, err := h.ranker.Rank(ctx, allTerms, sparseHits, semanticHits, params)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: fmt.Sprintf("ranking error: %v", err),
			Code:  500,
		})
		return
	}

	// Apply MustNot exclusions
	if len(parsed.MustNot) > 0 {
		excluded := make(map[string]struct{})
		for _, term := range parsed.MustNot {
			excluded[term] = struct{}{}
		}
		filtered := ranked[:0]
		for _, r := range ranked {
			skip := false
			for term := range excluded {
				if containsTermInText(r.Title, term) || containsTermInText(r.Snippet, term) {
					skip = true
					break
				}
			}
			if !skip {
				filtered = append(filtered, r)
			}
		}
		ranked = filtered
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
			SparseScore:   r.SparseScore,
			SemanticScore: r.SemanticScore,
			PageRank:      r.PageRank,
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

// containsTermInText checks if a stemmed term appears in text (case-insensitive).
func containsTermInText(text, term string) bool {
	return len(term) > 0 && len(text) > 0 &&
		strings.Contains(strings.ToLower(text), term)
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

	ctx := r.Context()

	// Check DB
	if err := h.db.Pool.Ping(ctx); err != nil {
		resp.Status = "degraded"
		resp.Database = fmt.Sprintf("error: %v", err)
	}

	// Check Qdrant
	if err := h.vstore.Ping(ctx); err != nil {
		resp.Status = "degraded"
		resp.Qdrant = fmt.Sprintf("error: %v", err)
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

// ProcessCrawl runs the full crawl → parse → index → embed → PageRank pipeline.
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

		// Store link graph for PageRank
		if err := db.InsertLinks(ctx, pageID, page.Links); err != nil {
			log.Printf("[pipeline] Link insert error for %s: %v", page.URL, err)
		}

		// Build field-weighted inverted index
		bodyTokens := nlp.Process(page.RawText)
		titleTokens := nlp.Process(page.Title)
		if err := idx.BuildIndex(ctx, pageID, bodyTokens, titleTokens); err != nil {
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

	// Compute PageRank after crawl completes
	if processed > 0 {
		log.Println("[pipeline] Computing PageRank...")
		if err := db.ComputePageRank(ctx, 20, 0.85); err != nil {
			log.Printf("[pipeline] PageRank error: %v", err)
		}
	}

	log.Printf("[pipeline] Pipeline complete — %d pages processed", processed)
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
