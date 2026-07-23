package index

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SearchHit represents a single match from the inverted index.
type SearchHit struct {
	PageID    int64
	Term      string
	Frequency int
	Positions []int
	TFIDFScore float64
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
// It first removes any existing entries for the page (for re-indexing).
func (idx *InvertedIndex) BuildIndex(ctx context.Context, pageID int64, tokens []string) error {
	// Delete old entries for this page
	if err := idx.DeletePageIndex(ctx, pageID); err != nil {
		return err
	}

	// Count term frequencies and track positions
	termFreq := make(map[string]int)
	termPos := make(map[string][]int)

	for pos, token := range tokens {
		termFreq[token]++
		termPos[token] = append(termPos[token], pos)
	}

	// Batch insert into inverted_index
	for term, freq := range termFreq {
		_, err := idx.pool.Exec(ctx,
			`INSERT INTO inverted_index (term, page_id, frequency, positions)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (term, page_id) DO UPDATE
			 SET frequency = EXCLUDED.frequency, positions = EXCLUDED.positions`,
			term, pageID, freq, termPos[term],
		)
		if err != nil {
			return fmt.Errorf("insert index term %q for page %d: %w", term, pageID, err)
		}
	}

	// Update document frequency table
	for term := range termFreq {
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

// Search looks up terms in the inverted index and returns matching pages
// with their frequencies.
func (idx *InvertedIndex) Search(ctx context.Context, terms []string) ([]SearchHit, error) {
	if len(terms) == 0 {
		return nil, nil
	}

	// Query: find pages matching any of the search terms, aggregate scores
	query := `
		SELECT ii.page_id, ii.term, ii.frequency, ii.positions
		FROM inverted_index ii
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
		if err := rows.Scan(&h.PageID, &h.Term, &h.Frequency, &h.Positions); err != nil {
			return nil, fmt.Errorf("scan search hit: %w", err)
		}
		hits = append(hits, h)
	}

	return hits, rows.Err()
}

// DeletePageIndex removes all index entries for a given page (for re-indexing).
func (idx *InvertedIndex) DeletePageIndex(ctx context.Context, pageID int64) error {
	// First, decrement doc_frequency for each term that was indexed for this page
	_, err := idx.pool.Exec(ctx,
		`UPDATE doc_frequency df
		 SET doc_count = df.doc_count - 1
		 FROM inverted_index ii
		 WHERE ii.page_id = $1 AND ii.term = df.term`,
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
