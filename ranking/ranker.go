package ranking

import (
	"context"
	"sort"
	"strings"

	"github.com/vastavikadi/deber/config"
	"github.com/vastavikadi/deber/embeddings"
	"github.com/vastavikadi/deber/index"
	"github.com/vastavikadi/deber/storage"
)

// RankedResult is a fully scored and enriched search result.
type RankedResult struct {
	PageID        int64   `json:"page_id"`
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

// Ranker combines BM25, semantic, and PageRank scores for hybrid ranking.
type Ranker struct {
	cfg   *config.Config
	db    *storage.DB
	idx   *index.InvertedIndex
	store *embeddings.VectorStore
}

// NewRanker creates a new hybrid ranker.
func NewRanker(cfg *config.Config, db *storage.DB, idx *index.InvertedIndex, store *embeddings.VectorStore) *Ranker {
	return &Ranker{
		cfg:   cfg,
		db:    db,
		idx:   idx,
		store: store,
	}
}

// RankParams controls the ranking blend for a single query.
type RankParams struct {
	Alpha float64 // sparse (BM25) weight
	Beta  float64 // semantic weight
	Gamma float64 // PageRank weight
}

// Rank merges BM25 hits and semantic hits into a sorted list of ranked results.
func (r *Ranker) Rank(
	ctx context.Context,
	queryTerms []string,
	sparseHits []index.SearchHit,
	semanticHits []embeddings.VectorResult,
	params RankParams,
) ([]RankedResult, error) {
	totalDocs, _ := r.idx.GetTotalDocuments(ctx)
	avgDocLen, _ := r.idx.GetAvgDocLength(ctx)
	if avgDocLen == 0 {
		avgDocLen = 1 // prevent division by zero
	}

	titleBoost := r.cfg.TitleBoostFactor
	if titleBoost <= 0 {
		titleBoost = 3.0
	}

	// Aggregate BM25 scores per page with field weighting
	sparseByPage := make(map[int64]float64)
	for _, hit := range sparseHits {
		df, _ := r.idx.GetDocFrequency(ctx, hit.Term)
		bm25 := index.ComputeBM25(hit.Frequency, df, totalDocs, hit.DocLen, avgDocLen, 1.2, 0.75)

		// Title hits get boosted
		if hit.Field == "title" {
			bm25 *= titleBoost
		}

		sparseByPage[hit.PageID] += bm25
	}

	// Add proximity bonus for multi-term queries
	if len(queryTerms) >= 2 {
		pageHits := make(map[int64][]index.SearchHit)
		for _, hit := range sparseHits {
			pageHits[hit.PageID] = append(pageHits[hit.PageID], hit)
		}
		for pageID, hits := range pageHits {
			proxScore := index.ProximityScore(hits, queryTerms, pageID)
			// Proximity bonus: up to 30% of the BM25 score
			sparseByPage[pageID] *= (1.0 + 0.3*proxScore)
		}
	}

	// Normalize sparse scores to [0, 1]
	maxSparse := 0.0
	for _, score := range sparseByPage {
		if score > maxSparse {
			maxSparse = score
		}
	}

	// Aggregate semantic scores per page
	semanticByPage := make(map[int64]float64)
	for _, hit := range semanticHits {
		if float64(hit.Score) > semanticByPage[hit.PageID] {
			semanticByPage[hit.PageID] = float64(hit.Score)
		}
	}

	// Merge all page IDs
	allPageIDs := make(map[int64]struct{})
	for id := range sparseByPage {
		allPageIDs[id] = struct{}{}
	}
	for id := range semanticByPage {
		allPageIDs[id] = struct{}{}
	}

	// Compute combined scores and fetch metadata
	results := make([]RankedResult, 0, len(allPageIDs))
	for pageID := range allPageIDs {
		sparseScore := 0.0
		if maxSparse > 0 {
			sparseScore = sparseByPage[pageID] / maxSparse
		}
		semanticScore := semanticByPage[pageID]

		// Fetch PageRank
		pageRank, _ := r.db.GetPageRank(ctx, pageID)

		combinedScore := params.Alpha*sparseScore + params.Beta*semanticScore + params.Gamma*pageRank

		page, err := r.db.GetPageByID(ctx, pageID)
		if err != nil {
			continue // Skip pages we can't find
		}

		snippet := generateSnippet(page.RawText, queryTerms, 200)

		results = append(results, RankedResult{
			PageID:        pageID,
			URL:           page.URL,
			Title:         page.Title,
			Description:   page.Description,
			Snippet:       snippet,
			Score:         combinedScore,
			SparseScore:   sparseScore,
			SemanticScore: semanticScore,
			PageRank:      pageRank,
			Language:      page.Language,
			LastCrawled:   page.LastCrawlAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	// Sort by combined score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// DefaultParams returns the ranking parameters from config.
func (r *Ranker) DefaultParams() RankParams {
	return RankParams{
		Alpha: r.cfg.RankAlphaSparse,
		Beta:  r.cfg.RankBetaSemantic,
		Gamma: r.cfg.RankGammaPageRank,
	}
}

// AdaptiveParams adjusts weights based on query characteristics.
// Short keyword queries (≤2 terms) favor BM25; long natural language queries favor semantic.
func (r *Ranker) AdaptiveParams(queryTerms []string) RankParams {
	if !r.cfg.RankAdaptive {
		return r.DefaultParams()
	}

	n := len(queryTerms)
	switch {
	case n <= 2:
		// Short query: favor exact BM25 matches
		return RankParams{Alpha: 0.50, Beta: 0.30, Gamma: 0.20}
	case n <= 5:
		// Medium query: balanced
		return r.DefaultParams()
	default:
		// Long query: favor semantic understanding
		return RankParams{Alpha: 0.20, Beta: 0.60, Gamma: 0.20}
	}
}

// generateSnippet extracts a text excerpt around the first occurrence of a query term.
func generateSnippet(text string, queryTerms []string, maxLen int) string {
	if text == "" {
		return ""
	}

	lower := strings.ToLower(text)

	// Find the first query term occurrence
	bestPos := -1
	for _, term := range queryTerms {
		pos := strings.Index(lower, term)
		if pos >= 0 && (bestPos < 0 || pos < bestPos) {
			bestPos = pos
		}
	}

	if bestPos < 0 {
		// No match found, return the beginning
		if len(text) <= maxLen {
			return text
		}
		return text[:maxLen] + "..."
	}

	// Center the snippet around the match
	start := bestPos - maxLen/2
	if start < 0 {
		start = 0
	}
	end := start + maxLen
	if end > len(text) {
		end = len(text)
	}

	snippet := text[start:end]

	// Clean up: trim to word boundaries
	if start > 0 {
		if idx := strings.IndexByte(snippet, ' '); idx >= 0 {
			snippet = "..." + snippet[idx+1:]
		}
	}
	if end < len(text) {
		if idx := strings.LastIndexByte(snippet, ' '); idx >= 0 {
			snippet = snippet[:idx] + "..."
		}
	}

	return snippet
}
