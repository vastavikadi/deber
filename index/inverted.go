package index

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SearchHit represents a single match from the inverted index.
type SearchHit struct {
	PageID    int64
	Term      string
	Field     string // "body" or "title"
	Frequency int
	Positions []int
	DocLen    int // word_count of the document
}

// InvertedIndex manages the inverted index in PostgreSQL.
type InvertedIndex struct {
	pool *pgxpool.Pool
}

// NewInvertedIndex creates a new inverted index backed by the given pool.
func NewInvertedIndex(pool *pgxpool.Pool) *InvertedIndex {
	return &InvertedIndex{pool: pool}
}

// BuildIndex inserts term frequencies and positions for a page into the index.
// It indexes both body and title tokens separately for field-weighted scoring.
func (idx *InvertedIndex) BuildIndex(ctx context.Context, pageID int64, bodyTokens []string, titleTokens []string) error {
	// Delete old entries for this page
	if err := idx.DeletePageIndex(ctx, pageID); err != nil {
		return err
	}

	// Index body tokens
	if err := idx.insertFieldTokens(ctx, pageID, "body", bodyTokens); err != nil {
		return fmt.Errorf("index body tokens: %w", err)
	}

	// Index title tokens
	if err := idx.insertFieldTokens(ctx, pageID, "title", titleTokens); err != nil {
		return fmt.Errorf("index title tokens: %w", err)
	}

	// Update document frequency table (count unique terms across both fields)
	allTerms := make(map[string]struct{})
	for _, t := range bodyTokens {
		allTerms[t] = struct{}{}
	}
	for _, t := range titleTokens {
		allTerms[t] = struct{}{}
	}

	for term := range allTerms {
		_, err := idx.pool.Exec(ctx,
			`INSERT INTO doc_frequency (term, doc_count) VALUES ($1, 1)
			 ON CONFLICT (term) DO UPDATE SET doc_count = doc_frequency.doc_count + 1`,
			term,
		)
		if err != nil {
			return fmt.Errorf("update doc frequency for %q: %w", term, err)
		}
	}

	return nil
}

// insertFieldTokens inserts tokens for a specific field (body or title).
func (idx *InvertedIndex) insertFieldTokens(ctx context.Context, pageID int64, field string, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}

	termFreq := make(map[string]int)
	termPos := make(map[string][]int)

	for pos, token := range tokens {
		termFreq[token]++
		termPos[token] = append(termPos[token], pos)
	}

	for term, freq := range termFreq {
		_, err := idx.pool.Exec(ctx,
			`INSERT INTO inverted_index (term, page_id, field, frequency, positions)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (term, page_id, field) DO UPDATE
			 SET frequency = EXCLUDED.frequency, positions = EXCLUDED.positions`,
			term, pageID, field, freq, termPos[term],
		)
		if err != nil {
			return fmt.Errorf("insert index term %q (field=%s) for page %d: %w", term, field, pageID, err)
		}
	}

	return nil
}

// Search looks up terms in the inverted index and returns matching pages
// with their frequencies, positions, field, and document length.
func (idx *InvertedIndex) Search(ctx context.Context, terms []string) ([]SearchHit, error) {
	if len(terms) == 0 {
		return nil, nil
	}

	query := `
		SELECT ii.page_id, ii.term, ii.field, ii.frequency, ii.positions, p.word_count
		FROM inverted_index ii
		JOIN pages p ON p.id = ii.page_id
		WHERE ii.term = ANY($1)
		ORDER BY ii.frequency DESC
	`

	rows, err := idx.pool.Query(ctx, query, terms)
	if err != nil {
		return nil, fmt.Errorf("search inverted index: %w", err)
	}
	defer rows.Close()

	var hits []SearchHit
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.PageID, &h.Term, &h.Field, &h.Frequency, &h.Positions, &h.DocLen); err != nil {
			return nil, fmt.Errorf("scan search hit: %w", err)
		}
		hits = append(hits, h)
	}

	return hits, rows.Err()
}

// PhraseSearch finds pages where the given terms appear as a contiguous phrase.
// It queries all terms individually, then checks position data for adjacency.
func (idx *InvertedIndex) PhraseSearch(ctx context.Context, phraseTerms []string) ([]SearchHit, error) {
	if len(phraseTerms) < 2 {
		return idx.Search(ctx, phraseTerms)
	}

	// Get all hits for all terms in the phrase
	allHits, err := idx.Search(ctx, phraseTerms)
	if err != nil {
		return nil, err
	}

	// Group hits by (pageID, field) → term → positions
	type pageFieldKey struct {
		PageID int64
		Field  string
	}
	grouped := make(map[pageFieldKey]map[string][]int)
	docLens := make(map[pageFieldKey]int)

	for _, hit := range allHits {
		key := pageFieldKey{hit.PageID, hit.Field}
		if grouped[key] == nil {
			grouped[key] = make(map[string][]int)
		}
		grouped[key][hit.Term] = hit.Positions
		docLens[key] = hit.DocLen
	}

	// Filter: keep only pages where ALL phrase terms exist
	var phraseHits []SearchHit
	for key, termPositions := range grouped {
		// Check all terms are present
		allPresent := true
		for _, term := range phraseTerms {
			if _, ok := termPositions[term]; !ok {
				allPresent = false
				break
			}
		}
		if !allPresent {
			continue
		}

		// Check for contiguous positions
		if hasPhraseMatch(phraseTerms, termPositions) {
			// Aggregate frequency as phrase count
			phraseCount := countPhraseMatches(phraseTerms, termPositions)
			phraseHits = append(phraseHits, SearchHit{
				PageID:    key.PageID,
				Term:      phraseTerms[0], // representative term
				Field:     key.Field,
				Frequency: phraseCount,
				DocLen:    docLens[key],
			})
		}
	}

	return phraseHits, nil
}

// hasPhraseMatch checks if there's any position sequence where terms appear adjacently.
func hasPhraseMatch(terms []string, positions map[string][]int) bool {
	return countPhraseMatches(terms, positions) > 0
}

// countPhraseMatches counts how many times the exact phrase appears.
func countPhraseMatches(terms []string, positions map[string][]int) int {
	if len(terms) == 0 {
		return 0
	}

	firstTermPositions := positions[terms[0]]
	count := 0

	for _, startPos := range firstTermPositions {
		match := true
		for i := 1; i < len(terms); i++ {
			expectedPos := startPos + i
			termPositions := positions[terms[i]]
			if !containsInt(termPositions, expectedPos) {
				match = false
				break
			}
		}
		if match {
			count++
		}
	}

	return count
}

// containsInt checks if a sorted-ish slice contains a value.
func containsInt(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

// ProximityScore computes a proximity bonus based on how close query terms appear
// to each other in the document. Returns a score in [0, 1] where 1 means all terms
// are adjacent and 0 means maximally spread apart.
func ProximityScore(hits []SearchHit, queryTerms []string, pageID int64) float64 {
	if len(queryTerms) < 2 {
		return 1.0 // single term, perfect "proximity"
	}

	// Collect positions per term for this page (body field only)
	termPositions := make(map[string][]int)
	for _, hit := range hits {
		if hit.PageID == pageID && hit.Field == "body" {
			termPositions[hit.Term] = hit.Positions
		}
	}

	// Need at least 2 terms present
	presentTerms := 0
	for _, term := range queryTerms {
		if _, ok := termPositions[term]; ok {
			presentTerms++
		}
	}
	if presentTerms < 2 {
		return 0.0
	}

	// Find the minimum span that contains all present query terms
	minSpan := findMinSpan(queryTerms, termPositions)
	if minSpan <= 0 {
		return 0.0
	}

	// Ideal span is len(queryTerms) - 1 (all adjacent)
	idealSpan := float64(presentTerms - 1)
	if idealSpan <= 0 {
		return 1.0
	}

	// Score decays as span grows beyond ideal
	score := idealSpan / float64(minSpan)
	if score > 1.0 {
		score = 1.0
	}
	return score
}

// findMinSpan finds the minimum window size that contains at least one position
// from each present query term.
func findMinSpan(terms []string, positions map[string][]int) int {
	// Collect all (position, termIndex) pairs
	type posEntry struct {
		pos       int
		termIndex int
	}

	var entries []posEntry
	termIndices := make(map[string]int)
	idx := 0
	for _, term := range terms {
		if _, ok := positions[term]; !ok {
			continue
		}
		termIndices[term] = idx
		for _, pos := range positions[term] {
			entries = append(entries, posEntry{pos, idx})
		}
		idx++
	}

	numTerms := idx
	if numTerms < 2 {
		return 0
	}

	// Sort by position
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].pos < entries[j].pos
	})

	// Sliding window to find minimum span
	minSpan := math.MaxInt32
	termCount := make(map[int]int)
	covered := 0
	left := 0

	for right := 0; right < len(entries); right++ {
		ti := entries[right].termIndex
		if termCount[ti] == 0 {
			covered++
		}
		termCount[ti]++

		for covered == numTerms {
			span := entries[right].pos - entries[left].pos
			if span < minSpan {
				minSpan = span
			}

			li := entries[left].termIndex
			termCount[li]--
			if termCount[li] == 0 {
				covered--
			}
			left++
		}
	}

	if minSpan == math.MaxInt32 {
		return 0
	}
	return minSpan
}

// DeletePageIndex removes all index entries for a given page (for re-indexing).
func (idx *InvertedIndex) DeletePageIndex(ctx context.Context, pageID int64) error {
	// First, decrement doc_frequency for each term that was indexed for this page
	// Only decrement once per unique term (not per field)
	_, err := idx.pool.Exec(ctx,
		`UPDATE doc_frequency df
		 SET doc_count = df.doc_count - 1
		 FROM (SELECT DISTINCT term FROM inverted_index WHERE page_id = $1) AS terms
		 WHERE terms.term = df.term`,
		pageID,
	)
	if err != nil {
		return fmt.Errorf("decrement doc_frequency for page %d: %w", pageID, err)
	}

	// Delete stale doc_frequency entries
	_, _ = idx.pool.Exec(ctx, "DELETE FROM doc_frequency WHERE doc_count <= 0")

	// Delete the index entries
	_, err = idx.pool.Exec(ctx, "DELETE FROM inverted_index WHERE page_id = $1", pageID)
	if err != nil {
		return fmt.Errorf("delete index for page %d: %w", pageID, err)
	}
	return nil
}

// GetDocFrequency returns the number of documents containing the given term.
func (idx *InvertedIndex) GetDocFrequency(ctx context.Context, term string) (int, error) {
	var count int
	err := idx.pool.QueryRow(ctx,
		"SELECT COALESCE(doc_count, 0) FROM doc_frequency WHERE term = $1", term,
	).Scan(&count)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return 0, nil
		}
		return 0, fmt.Errorf("get doc frequency for %q: %w", term, err)
	}
	return count, nil
}

// GetTotalDocuments returns the total number of indexed pages.
func (idx *InvertedIndex) GetTotalDocuments(ctx context.Context) (int, error) {
	var count int
	err := idx.pool.QueryRow(ctx, "SELECT COUNT(*) FROM pages").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("get total documents: %w", err)
	}
	return count, nil
}

// GetAvgDocLength returns the average word_count across all pages.
func (idx *InvertedIndex) GetAvgDocLength(ctx context.Context) (float64, error) {
	var avg float64
	err := idx.pool.QueryRow(ctx, "SELECT COALESCE(AVG(word_count), 0) FROM pages").Scan(&avg)
	if err != nil {
		return 0, fmt.Errorf("get avg doc length: %w", err)
	}
	return avg, nil
}
