package ranking

import (
	"context"
	"sort"
	"strings"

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
	TFIDFScore    float64 `json:"tfidf_score"`
	SemanticScore float64 `json:"semantic_score"`
	Language      string  `json:"language"`
	LastCrawled   string  `json:"last_crawled"`
}

// Ranker combines TF-IDF and semantic scores for hybrid ranking.
type Ranker struct {
	db    *storage.DB
	idx   *index.InvertedIndex
	store *embeddings.VectorStore
}

// NewRanker creates a new hybrid ranker.
func NewRanker(db *storage.DB, idx *index.InvertedIndex, store *embeddings.VectorStore) *Ranker {
	return &Ranker{
		db:    db,
		idx:   idx,
		store: store,
	}
}

// Rank merges TF-IDF hits and semantic hits into a sorted list of ranked results.
// alpha controls the blend: score = alpha * tfidf + (1-alpha) * semantic
func (r *Ranker) Rank(
	ctx context.Context,
	queryTerms []string,
	tfidfHits []index.SearchHit,
	semanticHits []embeddings.VectorResult,
	alpha float64,
) ([]RankedResult, error) {
	// Aggregate TF-IDF scores per page
	totalDocs, _ := r.idx.GetTotalDocuments(ctx)

	tfidfByPage := make(map[int64]float64)
	for _, hit := range tfidfHits {
		df, _ := r.idx.GetDocFrequency(ctx, hit.Term)
		score := index.ComputeTFIDF(hit.Frequency, df, totalDocs)
		tfidfByPage[hit.PageID] += score
	}

	// Normalize TF-IDF scores to [0, 1]
	maxTFIDF := 0.0
	for _, score := range tfidfByPage {
		if score > maxTFIDF {
			maxTFIDF = score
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
	for id := range tfidfByPage {
		allPageIDs[id] = struct{}{}
	}
	for id := range semanticByPage {
		allPageIDs[id] = struct{}{}
	}

	// Compute combined scores and fetch metadata
	results := make([]RankedResult, 0, len(allPageIDs))
	for pageID := range allPageIDs {
		tfidfScore := 0.0
		if maxTFIDF > 0 {
			tfidfScore = tfidfByPage[pageID] / maxTFIDF
		}
		semanticScore := semanticByPage[pageID]

		combinedScore := alpha*tfidfScore + (1-alpha)*semanticScore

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
			TFIDFScore:    tfidfScore,
			SemanticScore: semanticScore,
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
